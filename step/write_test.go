package step

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

type testEntity struct {
	id    uint32
	typ   string
	attrs []any
}

func (e *testEntity) EntityID() uint32      { return e.id }
func (e *testEntity) SetEntityID(id uint32) { e.id = id }
func (e *testEntity) EntityType() string    { return e.typ }
func (e *testEntity) Attrs() []any          { return e.attrs }

func TestEscape(t *testing.T) {
	cases := []struct{ in, want string }{
		{"O'Brien", "O''Brien"},
		{`a\b`, `a\\b`},
		{"plain ASCII 123", "plain ASCII 123"},
		{"中文", `\X2\4E2D\X0\\X2\6587\X0\`},
		{"😀", `\X4\0001F600\X0\`},
		{"\x01", `\X\01`},
	}
	for _, tc := range cases {
		if got := Escape(tc.in); got != tc.want {
			t.Errorf("Escape(%q) = %q, want %q", tc.in, got, tc.want)
		}
		if got := Unescape(tc.want); got != tc.in {
			t.Errorf("Unescape(%q) = %q, want %q", tc.want, got, tc.in)
		}
	}
}

func TestWriteModel(t *testing.T) {
	other := &testEntity{id: 2, typ: "OTHER"}
	first := &testEntity{
		id:  1,
		typ: "TESTENTITY",
		attrs: []any{
			"a", nil, Derived{}, Enum("X"), true, 1.5, other,
			List{1, 2}, Typed{Name: "IFCLABEL", Value: "x"},
		},
	}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	w.WriteModel(Header{
		Name:      "test.ifc",
		TimeStamp: "2020-01-01T00:00:00",
		Schema:    []string{"IFC4"},
	}, []Entity{first, other})
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}
	want := "ISO-10303-21;\n" +
		"HEADER;\n" +
		"FILE_DESCRIPTION((''),'2;1');\n" +
		"FILE_NAME('test.ifc','2020-01-01T00:00:00',(''),(''),'go-ifc','go-ifc','');\n" +
		"FILE_SCHEMA(('IFC4'));\n" +
		"ENDSEC;\n" +
		"DATA;\n" +
		"#1=TESTENTITY('a',$,*,.X.,.T.,1.5,#2,(1,2),IFCLABEL('x'));\n" +
		"#2=OTHER();\n" +
		"ENDSEC;\n" +
		"END-ISO-10303-21;\n"
	if buf.String() != want {
		t.Fatalf("output:\n%s\nwant:\n%s", buf.String(), want)
	}
}

func TestRealFormat(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{1, "1."},
		{1.5, "1.5"},
		{1e6, "1.E+06"},
		{math.Copysign(0, -1), "-0."},
	}
	for _, tc := range cases {
		var buf bytes.Buffer
		w := NewWriter(&buf)
		w.value(tc.in)
		if err := w.Err(); err != nil {
			t.Fatal(err)
		}
		if buf.String() != tc.want {
			t.Errorf("real %v = %q, want %q", tc.in, buf.String(), tc.want)
		}
	}
}

func TestWriterRejectsBadValues(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	w.value(make(chan int))
	if w.Err() == nil {
		t.Fatal("expected an error for an unsupported value")
	}
	buf.Reset()
	w = NewWriter(&buf)
	w.WriteEntity(&testEntity{id: 0, typ: "X"})
	if w.Err() == nil || !strings.Contains(w.Err().Error(), "no id") {
		t.Fatalf("expected a no-id error, got %v", w.Err())
	}
}

func FuzzEscapeRoundTrip(f *testing.F) {
	f.Add("plain")
	f.Add("O'Brien")
	f.Add(`a\b`)
	f.Add("中文")
	f.Add("😀")
	f.Add("\x01")
	f.Fuzz(func(t *testing.T, s string) {
		if !validUTF8(s) {
			return
		}
		if got := Unescape(Escape(s)); got != s {
			t.Fatalf("round trip %q -> %q -> %q", s, Escape(s), got)
		}
	})
}

func TestWriterRejectsNonFinite(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		var buf bytes.Buffer
		w := NewWriter(&buf)
		w.value(v)
		if w.Err() == nil {
			t.Errorf("writer accepted %v", v)
		}
	}
}

func TestForwardReference(t *testing.T) {
	first := &testEntity{id: 1, typ: "A", attrs: []any{Ref{ID: 2}}}
	second := &testEntity{id: 2, typ: "B"}
	var buf bytes.Buffer
	w := NewWriter(&buf)
	w.WriteModel(Header{Name: "x.ifc", TimeStamp: "2020-01-01T00:00:00", Schema: []string{"IFC4"}}, []Entity{first, second})
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}
	f, err := Parse(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	ref, ok := f.ByID[1].Args[0].(Ref)
	if !ok || f.ByID[ref.ID] == nil {
		t.Fatalf("forward reference did not resolve: %#v", f.ByID[1].Args[0])
	}
}
