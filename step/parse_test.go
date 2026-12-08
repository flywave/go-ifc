package step

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

const sample = `ISO-10303-21;
HEADER;
FILE_DESCRIPTION((''),'2;1');
FILE_NAME('a.ifc','2020-01-01T00:00:00',(''),(''),'','','');
FILE_SCHEMA(('IFC4'));
ENDSEC;
DATA;
#1=IFCTEST('a',$,*,.X.,.T.,1.5,#2,(1,2),IFCLABEL('x'));
#2=OTHER();
ENDSEC;
END-ISO-10303-21;
`

func TestParse(t *testing.T) {
	f, err := ParseString(sample)
	if err != nil {
		t.Fatal(err)
	}
	if f.Schema != "IFC4" {
		t.Errorf("schema %q, want IFC4", f.Schema)
	}
	if len(f.Instances) != 2 {
		t.Fatalf("instances %d, want 2", len(f.Instances))
	}
	first := f.ByID[1]
	if first == nil || first.Type != "IFCTEST" {
		t.Fatalf("first instance %+v", first)
	}
	want := []any{
		"a",
		nil,
		Derived{},
		Enum("X"),
		true,
		1.5,
		Ref{ID: 2},
		List{int64(1), int64(2)},
		Typed{Name: "IFCLABEL", Value: "x"},
	}
	if !reflect.DeepEqual(first.Args, want) {
		t.Fatalf("args:\n%#v\nwant:\n%#v", first.Args, want)
	}
	if second := f.ByID[2]; second == nil || second.Type != "OTHER" || len(second.Args) != 0 {
		t.Fatalf("second instance %+v", second)
	}
}

func TestParseWriteRoundTrip(t *testing.T) {
	f, err := ParseString(sample)
	if err != nil {
		t.Fatal(err)
	}
	var entities []Entity
	for _, inst := range f.Instances {
		entities = append(entities, &roundTripEntity{inst: inst})
	}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	w.WriteModel(Header{Name: "a.ifc", TimeStamp: "2020-01-01T00:00:00", Schema: []string{"IFC4"}}, entities)
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}
	g, err := Parse(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Instances) != len(f.Instances) {
		t.Fatalf("round trip instances %d, want %d", len(g.Instances), len(f.Instances))
	}
	if !reflect.DeepEqual(g.ByID[1].Args, f.ByID[1].Args) {
		t.Fatalf("round trip args:\n%#v\nwant:\n%#v", g.ByID[1].Args, f.ByID[1].Args)
	}
}

type roundTripEntity struct{ inst *Instance }

func (e *roundTripEntity) EntityID() uint32      { return e.inst.ID }
func (e *roundTripEntity) SetEntityID(id uint32) { e.inst.ID = id }
func (e *roundTripEntity) EntityType() string    { return e.inst.Type }
func (e *roundTripEntity) Attrs() []any          { return e.inst.Args }

func FuzzParse(f *testing.F) {
	f.Add([]byte(sample))
	f.Add([]byte("ISO-10303-21;HEADER;FILE_SCHEMA(('IFC4'));ENDSEC;DATA;ENDSEC;END-ISO-10303-21;"))
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := Parse(data)
		if err != nil {
			return
		}
		for _, inst := range file.Instances {
			if inst == nil || inst.ID == 0 || inst.Type == "" {
				t.Fatalf("parsed an empty instance")
			}
			for _, arg := range inst.Args {
				walkParsed(arg, func(v any) {
					switch x := v.(type) {
					case Ref:
						if x.ID == 0 {
							t.Fatalf("#%d has a zero reference", inst.ID)
						}
					case List:
						_ = x
					}
				})
			}
		}
	})
}

func walkParsed(v any, fn func(any)) {
	fn(v)
	switch x := v.(type) {
	case List:
		for _, item := range x {
			walkParsed(item, fn)
		}
	case []any:
		for _, item := range x {
			walkParsed(item, fn)
		}
	case Typed:
		walkParsed(x.Value, fn)
	}
}

func TestParseRejectsMalformed(t *testing.T) {
	cases := []string{
		"",
		"ISO-10303-21;",
		"ISO-10303-21;HEADER;FILE_SCHEMA(('IFC4'));ENDSEC;DATA;#1=X('unterminated);ENDSEC;END-ISO-10303-21;",
		"ISO-10303-21;HEADER;FILE_SCHEMA(('IFC4'));ENDSEC;DATA;#1=X(1);#1=Y(2);ENDSEC;END-ISO-10303-21;",
		"ISO-10303-21;HEADER;FILE_SCHEMA(('IFC4'));ENDSEC;DATA;#1=X(1)ENDSEC;END-ISO-10303-21;",
		"ISO-10303-21;HEADER;FILE_SCHEMA(('IFC4'));ENDSEC;DATA;#1=X(1.2.3);ENDSEC;END-ISO-10303-21;",
	}
	for _, src := range cases {
		if _, err := ParseString(src); err == nil {
			t.Errorf("Parse accepted malformed input %q", src)
		}
	}
}

func TestParseCRLFAndComments(t *testing.T) {
	src := strings.ReplaceAll(sample, "\n", "\r\n")
	src = strings.Replace(src, "ISO-10303-21;", "ISO-10303-21; /* comment */", 1)
	src = strings.Replace(src, "#1=IFCTEST", "#1=IFCTEST /* c */", 1)
	f, err := ParseString(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Instances) != 2 || f.ByID[1].Type != "IFCTEST" {
		t.Fatalf("parsed %+v", f.Instances)
	}
}

func TestLargeID(t *testing.T) {
	e := &testEntity{id: 4294967295, typ: "A"}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	w.WriteModel(Header{Name: "x.ifc", TimeStamp: "2020-01-01T00:00:00", Schema: []string{"IFC4"}}, []Entity{e})
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}
	f, err := Parse(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if f.ByID[4294967295] == nil {
		t.Fatalf("large id not preserved: %s", buf.String())
	}
}
