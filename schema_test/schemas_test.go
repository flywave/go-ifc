package schema_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/flywave/go-ifc/ifc2x3"
	"github.com/flywave/go-ifc/ifc4"
	"github.com/flywave/go-ifc/ifc4x1"
	"github.com/flywave/go-ifc/ifc4x2"
	"github.com/flywave/go-ifc/ifc4x3"
	"github.com/flywave/go-ifc/ifc4x3add1"
	"github.com/flywave/go-ifc/ifc4x3add2"
	"github.com/flywave/go-ifc/ifc4x3tc1"
	"github.com/flywave/go-ifc/step"
)

func TestSchemaVersions(t *testing.T) {
	checks := []struct {
		name     string
		schema   string
		entities int
		selects  int
		enums    int
		typedefs int
	}{
		{"ifc2x3", "IFC2X3", 653, 46, 164, 117},
		{"ifc4", "IFC4", 776, 60, 207, 130},
		{"ifc4x1", "IFC4X1", 801, 60, 210, 130},
		{"ifc4x2", "IFC4X2", 816, 60, 217, 130},
		{"ifc4x3", "IFC4X3", 872, 61, 248, 130},
		{"ifc4x3tc1", "IFC4X3_TC1", 872, 61, 243, 131},
		{"ifc4x3add1", "IFC4X3_ADD1", 876, 61, 243, 132},
		{"ifc4x3add2", "IFC4X3_ADD2", 876, 61, 243, 132},
	}
	got := []struct {
		schema   string
		entities int
		selects  int
		enums    int
		typedefs int
	}{
		{ifc2x3.SchemaName, ifc2x3.EntityCount, ifc2x3.SelectCount, ifc2x3.EnumCount, ifc2x3.TypeDeclCount},
		{ifc4.SchemaName, ifc4.EntityCount, ifc4.SelectCount, ifc4.EnumCount, ifc4.TypeDeclCount},
		{ifc4x1.SchemaName, ifc4x1.EntityCount, ifc4x1.SelectCount, ifc4x1.EnumCount, ifc4x1.TypeDeclCount},
		{ifc4x2.SchemaName, ifc4x2.EntityCount, ifc4x2.SelectCount, ifc4x2.EnumCount, ifc4x2.TypeDeclCount},
		{ifc4x3.SchemaName, ifc4x3.EntityCount, ifc4x3.SelectCount, ifc4x3.EnumCount, ifc4x3.TypeDeclCount},
		{ifc4x3tc1.SchemaName, ifc4x3tc1.EntityCount, ifc4x3tc1.SelectCount, ifc4x3tc1.EnumCount, ifc4x3tc1.TypeDeclCount},
		{ifc4x3add1.SchemaName, ifc4x3add1.EntityCount, ifc4x3add1.SelectCount, ifc4x3add1.EnumCount, ifc4x3add1.TypeDeclCount},
		{ifc4x3add2.SchemaName, ifc4x3add2.EntityCount, ifc4x3add2.SelectCount, ifc4x3add2.EnumCount, ifc4x3add2.TypeDeclCount},
	}
	for i, want := range checks {
		if got[i] != (struct {
			schema   string
			entities int
			selects  int
			enums    int
			typedefs int
		}{want.schema, want.entities, want.selects, want.enums, want.typedefs}) {
			t.Errorf("%s: got %+v, want %+v", want.name, got[i], want)
		}
	}
}

func TestEntityMetadata(t *testing.T) {
	cases := []struct {
		name string
		meta map[string]struct {
			Abstract bool
			Super    string
			Attrs    []struct {
				Name     string
				Optional bool
				Derived  bool
			}
		}
	}{
		// The metadata types are package-local, so each package is checked by
		// its own test below. This test only verifies the shape via IFC4.
	}
	_ = cases
	if len(ifc4.Entities) != ifc4.EntityCount {
		t.Fatalf("IFC4 metadata %d, want %d", len(ifc4.Entities), ifc4.EntityCount)
	}
	wall, ok := ifc4.Entities["IfcWall"]
	if !ok {
		t.Fatal("IfcWall metadata absent")
	}
	if len(wall.Attrs) != 9 || wall.Attrs[8].Name != "PredefinedType" {
		t.Errorf("IfcWall attrs %+v", wall.Attrs)
	}
	for name, e := range ifc4.Entities {
		if e.Name != name {
			t.Errorf("%s metadata name %q", name, e.Name)
		}
		if e.Super != "" {
			if _, ok := ifc4.Entities[e.Super]; !ok {
				t.Errorf("%s super %q is not an entity", name, e.Super)
			}
		}
	}
}

func TestSelfCheck(t *testing.T) {
	checks := map[string]func() error{
		"ifc2x3":     ifc2x3.SelfCheck,
		"ifc4":       ifc4.SelfCheck,
		"ifc4x1":     ifc4x1.SelfCheck,
		"ifc4x2":     ifc4x2.SelfCheck,
		"ifc4x3":     ifc4x3.SelfCheck,
		"ifc4x3tc1":  ifc4x3tc1.SelfCheck,
		"ifc4x3add1": ifc4x3add1.SelfCheck,
		"ifc4x3add2": ifc4x3add2.SelfCheck,
	}
	for name, check := range checks {
		if err := check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSchemaSerialization(t *testing.T) {
	t.Run("ifc2x3", func(t *testing.T) {
		point := &ifc2x3.IfcCartesianPoint{Coordinates: []ifc2x3.IfcLengthMeasure{1, 2, 3}}
		pv := &ifc2x3.IfcPropertySingleValue{Name: "P", NominalValue: ifc2x3.IfcLabel("x")}
		out := write(t, ifc2x3.SchemaName, point, pv)
		if !strings.Contains(out, "IFCCARTESIANPOINT((1.,2.,3.))") {
			t.Errorf("point output:\n%s", out)
		}
		if !strings.Contains(out, "IFCLABEL('x')") {
			t.Errorf("typed value missing:\n%s", out)
		}
	})
	t.Run("ifc4", func(t *testing.T) {
		point := &ifc4.IfcCartesianPoint{Coordinates: []ifc4.IfcLengthMeasure{1, 2, 3}}
		unit := &ifc4.IfcSIUnit{UnitType: ifc4.IfcUnitLENGTHUNIT, Name: ifc4.IfcSIUnitNameMETRE}
		out := write(t, ifc4.SchemaName, point, unit)
		if !strings.Contains(out, "IFCCARTESIANPOINT((1.,2.,3.))") {
			t.Errorf("point output:\n%s", out)
		}
		if !strings.Contains(out, "IFCSIUNIT(*,.LENGTHUNIT.,$,.METRE.)") {
			t.Errorf("SI unit output:\n%s", out)
		}
	})
	t.Run("ifc4-binary", func(t *testing.T) {
		pv := &ifc4.IfcPropertySingleValue{Name: "P", NominalValue: ifc4.IfcBinary("0F")}
		out := write(t, ifc4.SchemaName, pv)
		if !strings.Contains(out, `IFCBINARY("0F")`) {
			t.Errorf("binary typed value missing:\n%s", out)
		}
		tex := &ifc4.IfcBlobTexture{RasterFormat: "PNG", RasterCode: ifc4.IfcBinary("0F")}
		out = write(t, ifc4.SchemaName, tex)
		if !strings.Contains(out, `'PNG',"0F");`) {
			t.Errorf("direct binary attribute missing:\n%s", out)
		}
	})
	t.Run("ifc4x3add2", func(t *testing.T) {
		point := &ifc4x3add2.IfcCartesianPoint{Coordinates: []ifc4x3add2.IfcLengthMeasure{1, 2, 3}}
		out := write(t, ifc4x3add2.SchemaName, point)
		if !strings.Contains(out, "IFCCARTESIANPOINT((1.,2.,3.))") {
			t.Errorf("point output:\n%s", out)
		}
	})
}

func write(t *testing.T, schema string, entities ...step.Entity) string {
	t.Helper()
	for i, e := range entities {
		e.SetEntityID(uint32(i + 1))
	}
	var buf bytes.Buffer
	w := step.NewWriter(&buf)
	w.WriteModel(step.Header{Name: "test.ifc", TimeStamp: "2020-01-01T00:00:00", Schema: []string{schema}}, entities)
	if err := w.Err(); err != nil {
		t.Fatal(err)
	}
	f, err := step.Parse(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if f.Schema != schema {
		t.Fatalf("parsed schema %q, want %q", f.Schema, schema)
	}
	if len(f.Instances) != len(entities) {
		t.Fatalf("parsed %d instances, want %d", len(f.Instances), len(entities))
	}
	return buf.String()
}
