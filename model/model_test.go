package model

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
	"time"

	"github.com/flywave/go-ifc/ifc4"
	"github.com/flywave/go-ifc/step"
)

func testBuilder(m *Model) *Builder {
	b := NewBuilder(m)
	var n uint32
	b.NewGlobalID = func() ifc4.IfcGloballyUniqueId {
		n++
		var raw [16]byte
		binary.BigEndian.PutUint32(raw[12:], n)
		return ifc4.GlobalIDFromBytes(raw)
	}
	b.Now = func() time.Time { return time.Unix(0, 0) }
	return b
}

func buildTestModel(t *testing.T) (*Model, *ifc4.IfcWall, *ifc4.IfcSlab) {
	t.Helper()
	m := New("IFC4")
	m.SetHeader(step.Header{Name: "test.ifc", TimeStamp: "2020-01-01T00:00:00", Schema: []string{"IFC4"}})
	b := testBuilder(m)
	project := b.Project("Test Project")
	site := b.Site(project, "Site")
	building := b.Building(site, "Building")
	storey := b.Storey(building, "Level 1", 0)
	wall := b.Wall(storey, WallParams{
		Name:      "Wall 1",
		Start:     [3]float64{0, 0, 0},
		End:       [3]float64{10, 0, 0},
		Height:    3,
		Thickness: 0.2,
	})
	slab := b.Slab(storey, SlabParams{
		Name:      "Floor",
		Origin:    [3]float64{5, 3, 0},
		Width:     10,
		Depth:     6,
		Thickness: 0.2,
	})
	b.Door(storey, DoorParams{Name: "Door 1", Origin: [3]float64{2, 0, 0}})
	b.Window(storey, WindowParams{Name: "Window 1", Origin: [3]float64{6, 0, 1}})
	b.PropertySet(wall, "Pset_WallCommon", map[string]any{
		"IsExternal":  true,
		"LoadBearing": false,
		"Reference":   "W-1",
	})
	b.Material(wall, "Concrete")
	return m, wall, slab
}

func TestBuildWriteParse(t *testing.T) {
	m, _, _ := buildTestModel(t)
	data, err := m.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	f, err := step.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if f.Schema != "IFC4" {
		t.Fatalf("schema %q, want IFC4", f.Schema)
	}
	if len(f.Instances) == 0 {
		t.Fatal("no instances")
	}
	types := map[string]*step.Instance{}
	for _, inst := range f.Instances {
		if _, ok := types[inst.Type]; !ok {
			types[inst.Type] = inst
		}
	}
	for _, want := range []string{
		"IFCPROJECT", "IFCSITE", "IFCBUILDING", "IFCBUILDINGSTOREY",
		"IFCWALL", "IFCSLAB", "IFCDOOR", "IFCWINDOW",
		"IFCUNITASSIGNMENT", "IFCSIUNIT", "IFCGEOMETRICREPRESENTATIONCONTEXT",
		"IFCEXTRUDEDAREASOLID", "IFCRECTANGLEPROFILEDEF",
		"IFCSHAPEREPRESENTATION", "IFCPRODUCTDEFINITIONSHAPE",
		"IFCPROPERTYSET", "IFCPROPERTYSINGLEVALUE", "IFCRELDEFINESBYPROPERTIES",
		"IFCMATERIAL", "IFCRELASSOCIATESMATERIAL",
		"IFCRELCONTAINEDINSPATIALSTRUCTURE",
	} {
		if types[want] == nil {
			t.Errorf("missing %s", want)
		}
	}
	// Every reference resolves.
	for _, inst := range f.Instances {
		for _, arg := range inst.Args {
			walkValues(arg, func(v any) {
				if ref, ok := v.(step.Ref); ok && f.ByID[ref.ID] == nil {
					t.Errorf("#%d %s references missing #%d", inst.ID, inst.Type, ref.ID)
				}
			})
		}
	}

	wall := types["IFCWALL"]
	if len(wall.Args) != 9 {
		t.Fatalf("IFCWALL attrs %d, want 9", len(wall.Args))
	}
	if wall.Args[2] != "Wall 1" {
		t.Errorf("wall name %v", wall.Args[2])
	}
	if wall.Args[8] != step.Enum("STANDARD") {
		t.Errorf("wall predefined type %v", wall.Args[8])
	}

	unit := types["IFCSIUNIT"]
	if unit.Args[0] != (step.Derived{}) {
		t.Errorf("IFCSIUNIT derived slot %v", unit.Args[0])
	}
	if unit.Args[1] != step.Enum("LENGTHUNIT") || unit.Args[3] != step.Enum("METRE") {
		t.Errorf("IFCSIUNIT attrs %v", unit.Args)
	}

	// The wall's extrusion is 10 m long, 0.2 m thick and 3 m deep.
	var solid *step.Instance
	for _, inst := range f.Instances {
		if inst.Type != "IFCEXTRUDEDAREASOLID" {
			continue
		}
		ref, ok := inst.Args[0].(step.Ref)
		if !ok {
			continue
		}
		profile := f.ByID[ref.ID]
		if profile == nil || profile.Type != "IFCRECTANGLEPROFILEDEF" {
			continue
		}
		if profile.Args[3] == 10.0 && profile.Args[4] == 0.2 {
			solid = inst
			break
		}
	}
	if solid == nil {
		t.Fatal("wall extrusion not found")
	}
	if solid.Args[3] != 3.0 {
		t.Errorf("extrusion depth %v, want 3", solid.Args[3])
	}

	pset := types["IFCPROPERTYSET"]
	if pset.Args[2] != "Pset_WallCommon" {
		t.Errorf("property set name %v", pset.Args[2])
	}
	props, ok := pset.Args[4].(step.List)
	if !ok || len(props) != 3 {
		t.Fatalf("property set properties %v", pset.Args[4])
	}
	var isExternal any
	for _, prop := range props {
		ref := prop.(step.Ref)
		inst := f.ByID[ref.ID]
		if inst.Args[0] == "IsExternal" {
			isExternal = inst.Args[2]
		}
	}
	want := step.Typed{Name: "IFCBOOLEAN", Value: true}
	if isExternal != want {
		t.Errorf("IsExternal %#v, want %#v", isExternal, want)
	}
}

func TestChineseStrings(t *testing.T) {
	m := New("IFC4")
	m.SetHeader(step.Header{Name: "中文.ifc", TimeStamp: "2020-01-01T00:00:00", Schema: []string{"IFC4"}})
	b := testBuilder(m)
	project := b.Project("示例项目")
	site := b.Site(project, "场地")
	building := b.Building(site, "建筑")
	storey := b.Storey(building, "一层", 0)
	wall := b.Wall(storey, WallParams{Name: "墙体 1", End: [3]float64{5, 0, 0}})
	b.PropertySet(wall, "Pset_自定义", map[string]any{"备注": "中文属性"})
	data, err := m.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `\X2\`) {
		t.Fatal("output has no \\X2\\ escape")
	}
	f, err := step.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	var wallName any
	for _, inst := range f.Instances {
		if inst.Type == "IFCWALL" {
			wallName = inst.Args[2]
		}
	}
	if wallName != "墙体 1" {
		t.Errorf("wall name round trip %v", wallName)
	}
}

func TestDeterministicOutput(t *testing.T) {
	build := func() []byte {
		m, _, _ := buildTestModel(t)
		data, err := m.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	a, b := build(), build()
	if !bytes.Equal(a, b) {
		t.Fatal("two builds with the same ids and timestamp differ")
	}
}

func walkValues(v any, fn func(any)) {
	fn(v)
	switch x := v.(type) {
	case step.List:
		for _, item := range x {
			walkValues(item, fn)
		}
	case []any:
		for _, item := range x {
			walkValues(item, fn)
		}
	}
}

// TestModelSchemaConformance checks the builder's output against the IFC4
// metadata: every record's argument count matches the schema, derived slots
// are *, and required attributes are present.
func TestModelSchemaConformance(t *testing.T) {
	m, _, _ := buildTestModel(t)
	data, err := m.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	f, err := step.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	meta := make(map[string]ifc4.EntityMeta, len(ifc4.Entities))
	for name, m := range ifc4.Entities {
		meta[strings.ToUpper(name)] = m
	}
	for _, inst := range f.Instances {
		em, ok := meta[inst.Type]
		if !ok {
			t.Errorf("unknown entity type %s", inst.Type)
			continue
		}
		if len(inst.Args) != len(em.Attrs) {
			t.Errorf("%s #%d: %d args, schema says %d", inst.Type, inst.ID, len(inst.Args), len(em.Attrs))
			continue
		}
		for i, a := range em.Attrs {
			if a.Derived {
				if _, ok := inst.Args[i].(step.Derived); !ok {
					t.Errorf("%s #%d.%s: derived slot is not *", inst.Type, inst.ID, a.Name)
				}
				continue
			}
			if !a.Optional && inst.Args[i] == nil {
				t.Errorf("%s #%d.%s: required attribute is $", inst.Type, inst.ID, a.Name)
			}
		}
	}
}
