package schema_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flywave/go-ifc/ifc2x3"
	"github.com/flywave/go-ifc/step"
)

// TestRealIFC2X3Reference parses the IFC2X3 sample in the go-topo checkout
// (buildingElementProxy.ifc, 1,577 records) and checks every record against
// the generated IFC2X3 metadata.
func TestRealIFC2X3Reference(t *testing.T) {
	path, ok := realIFC2X3(t)
	if !ok {
		t.Skip("IFC2X3 sample absent; set GO_TOPO_DIR or RVT_IFC2X3")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := step.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if f.Schema != "IFC2X3" {
		t.Fatalf("schema %q, want IFC2X3", f.Schema)
	}
	if len(f.Instances) != 1577 {
		t.Fatalf("instances %d, want 1577", len(f.Instances))
	}
	counts := map[string]int{}
	for _, inst := range f.Instances {
		counts[inst.Type]++
	}
	for typ, want := range map[string]int{
		"IFCBUILDINGSTOREY": 1, "IFCBUILDING": 1, "IFCSITE": 1, "IFCPROJECT": 1,
		"IFCRELAGGREGATES": 4, "IFCRELCONTAINEDINSPATIALSTRUCTURE": 1,
	} {
		if counts[typ] != want {
			t.Errorf("%s = %d, want %d", typ, counts[typ], want)
		}
	}

	metaByUpper := make(map[string]ifc2x3.EntityMeta, len(ifc2x3.Entities))
	for name, meta := range ifc2x3.Entities {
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
		t.Errorf("unknown entity types: %v", unique(unknown))
	}
	if len(attrMismatch) > 0 {
		t.Errorf("attribute count mismatch: %v", unique(attrMismatch))
	}
	if len(required) > 0 {
		// Real exports are not always schema-valid: this sample omits
		// IfcOrganization.Name and IfcProject.GlobalId. Attribute counts,
		// derived slots and references are still hard checks; tolerate up to
		// one percent of required-absent slots.
		if len(required) > len(f.Instances)/100 {
			t.Errorf("%d required attributes are absent, first: %v", len(required), head(required, 10))
		} else {
			t.Logf("tolerated %d absent required attributes (real export): %v", len(required), head(required, 5))
		}
	}
	if len(derived) > 0 {
		t.Errorf("%d derived slots are not *, first: %v", len(derived), head(derived, 10))
	}

	entities := make([]step.Entity, 0, len(f.Instances))
	for _, inst := range f.Instances {
		entities = append(entities, &parsedEntity{inst: inst})
	}
	var buf bytes.Buffer
	w := step.NewWriter(&buf)
	w.WriteModel(step.Header{
		Name:      "roundtrip.ifc",
		TimeStamp: "2020-01-01T00:00:00",
		Schema:    []string{"IFC2X3"},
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
}

func realIFC2X3(t *testing.T) (string, bool) {
	t.Helper()
	if p := os.Getenv("RVT_IFC2X3"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	dir := os.Getenv("GO_TOPO_DIR")
	if dir == "" {
		dir = filepath.Join("..", "..", "go-topo")
	}
	p := filepath.Join(dir, "tests", "buildingElementProxy.ifc")
	if _, err := os.Stat(p); err == nil {
		return p, true
	}
	return "", false
}
