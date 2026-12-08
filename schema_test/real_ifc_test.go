package schema_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/flywave/go-ifc/ifc4"
	"github.com/flywave/go-ifc/step"
)

// TestRealIFC4Reference parses Revit's own IFC4 ReferenceView export of the
// magnetar Core Interior project. It checks the file's real records against
// the generated IFC4 metadata: every type is known, every record has the
// schema's attribute count, derived slots are * and required slots are present.
func TestRealIFC4Reference(t *testing.T) {
	path, ok := realIFC4(t)
	if !ok {
		t.Skip("2024_Core_Interior_slim.ifc absent; run tools/fetch-ifc-reference.sh")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != "bfdf36ffb0bb768f3409d818403990e64d4c262c6780603be87f8077387ad86d" {
		t.Fatalf("sha256 %s, want the pinned reference export", got)
	}

	f, err := step.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if f.Schema != "IFC4" {
		t.Fatalf("schema %q, want IFC4", f.Schema)
	}
	if len(f.Instances) != 19879 {
		t.Fatalf("instances %d, want 19879", len(f.Instances))
	}
	counts := map[string]int{}
	for _, inst := range f.Instances {
		counts[inst.Type]++
	}
	for typ, want := range map[string]int{
		"IFCWALL": 360, "IFCDOOR": 132, "IFCWINDOW": 6, "IFCSLAB": 80,
		"IFCCOLUMN": 256, "IFCBUILDINGSTOREY": 15,
		"IFCBUILDING": 1, "IFCSITE": 1, "IFCPROJECT": 1,
		"IFCRELAGGREGATES": 13, "IFCRELCONTAINEDINSPATIALSTRUCTURE": 14,
	} {
		if counts[typ] != want {
			t.Errorf("%s = %d, want %d", typ, counts[typ], want)
		}
	}

	metaByUpper := make(map[string]ifc4.EntityMeta, len(ifc4.Entities))
	for name, meta := range ifc4.Entities {
		metaByUpper[strings.ToUpper(name)] = meta
	}
	var unknown []string
	var attrMismatch, required, derived []string
	for _, inst := range f.Instances {
		meta, ok := metaByUpper[inst.Type]
		if !ok {
			unknown = append(unknown, inst.Type)
			continue
		}
		if len(inst.Args) != len(meta.Attrs) {
			attrMismatch = append(attrMismatch, inst.Type)
			continue
		}
		for i, a := range meta.Attrs {
			v := inst.Args[i]
			if a.Derived {
				if _, ok := v.(step.Derived); !ok {
					derived = append(derived, "#"+itoa(inst.ID)+" "+inst.Type+"."+a.Name)
				}
				continue
			}
			if !a.Optional && v == nil {
				required = append(required, "#"+itoa(inst.ID)+" "+inst.Type+"."+a.Name)
			}
		}
		for _, arg := range inst.Args {
			walkValue(arg, func(v any) {
				if ref, ok := v.(step.Ref); ok && f.ByID[ref.ID] == nil {
					t.Errorf("#%d %s references missing #%d", inst.ID, inst.Type, ref.ID)
				}
			})
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		t.Errorf("unknown entity types: %v", unique(unknown))
	}
	if len(attrMismatch) > 0 {
		sort.Strings(attrMismatch)
		t.Errorf("attribute count mismatch: %v", unique(attrMismatch))
	}
	if len(required) > 0 {
		t.Errorf("%d required attributes are absent, first: %v", len(required), head(required, 10))
	}
	if len(derived) > 0 {
		t.Errorf("%d derived slots are not *, first: %v", len(derived), head(derived, 10))
	}

	// Round-trip every record through the writer and parser.
	entities := make([]step.Entity, 0, len(f.Instances))
	for _, inst := range f.Instances {
		entities = append(entities, &parsedEntity{inst: inst})
	}
	var buf bytes.Buffer
	w := step.NewWriter(&buf)
	w.WriteModel(step.Header{
		Name:      "roundtrip.ifc",
		TimeStamp: "2020-01-01T00:00:00",
		Schema:    []string{"IFC4"},
	}, entities)
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}
	g, err := step.Parse(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Instances) != len(f.Instances) {
		t.Fatalf("round trip has %d instances, want %d", len(g.Instances), len(f.Instances))
	}
	gotCounts := map[string]int{}
	for _, inst := range g.Instances {
		gotCounts[inst.Type]++
	}
	for typ, want := range counts {
		if gotCounts[typ] != want {
			t.Errorf("round trip %s = %d, want %d", typ, gotCounts[typ], want)
		}
	}
}

type parsedEntity struct{ inst *step.Instance }

func (e *parsedEntity) EntityID() uint32      { return e.inst.ID }
func (e *parsedEntity) SetEntityID(id uint32) { e.inst.ID = id }
func (e *parsedEntity) EntityType() string    { return e.inst.Type }
func (e *parsedEntity) Attrs() []any          { return e.inst.Args }

func realIFC4(t *testing.T) (string, bool) {
	t.Helper()
	if dir := os.Getenv("RVT_DEMO_DIR"); dir != "" {
		p := filepath.Join(dir, "2024_Core_Interior_slim.ifc")
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	p := filepath.Join("..", "testdata", "demos", "2024_Core_Interior_slim.ifc")
	if _, err := os.Stat(p); err == nil {
		return p, true
	}
	return "", false
}

func walkValue(v any, fn func(any)) {
	fn(v)
	switch x := v.(type) {
	case step.List:
		for _, item := range x {
			walkValue(item, fn)
		}
	case []any:
		for _, item := range x {
			walkValue(item, fn)
		}
	case step.Typed:
		walkValue(x.Value, fn)
	}
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func head(in []string, n int) []string {
	if len(in) <= n {
		return in
	}
	return in[:n]
}

func itoa(n uint32) string {
	if n == 0 {
		return "0"
	}
	var b [10]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
