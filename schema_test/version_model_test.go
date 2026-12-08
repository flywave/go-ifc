package schema_test

import (
	"bytes"
	"testing"

	"github.com/flywave/go-ifc/ifc2x3"
	"github.com/flywave/go-ifc/ifc4"
	"github.com/flywave/go-ifc/ifc4x1"
	"github.com/flywave/go-ifc/ifc4x2"
	"github.com/flywave/go-ifc/ifc4x3"
	"github.com/flywave/go-ifc/ifc4x3add1"
	"github.com/flywave/go-ifc/ifc4x3add2"
	"github.com/flywave/go-ifc/ifc4x3tc1"
	"github.com/flywave/go-ifc/internal/minmodel"
	"github.com/flywave/go-ifc/step"
)

// TestVersionMinimalModel builds a valid one-wall project through the
// version-independent reflection fixture and writes it with that version's
// schema header. It exercises the writer for every version without a
// version-specific builder.
func TestVersionMinimalModel(t *testing.T) {
	cases := []struct {
		name   string
		schema string
		new    func(string) step.Entity
	}{
		{"ifc2x3", ifc2x3.SchemaName, ifc2x3.NewEntity},
		{"ifc4", ifc4.SchemaName, ifc4.NewEntity},
		{"ifc4x1", ifc4x1.SchemaName, ifc4x1.NewEntity},
		{"ifc4x2", ifc4x2.SchemaName, ifc4x2.NewEntity},
		{"ifc4x3", ifc4x3.SchemaName, ifc4x3.NewEntity},
		{"ifc4x3tc1", ifc4x3tc1.SchemaName, ifc4x3tc1.NewEntity},
		{"ifc4x3add1", ifc4x3add1.SchemaName, ifc4x3add1.NewEntity},
		{"ifc4x3add2", ifc4x3add2.SchemaName, ifc4x3add2.NewEntity},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			entities := minmodel.Build(minmodel.Schema{New: tc.new})
			var buf bytes.Buffer
			w := step.NewWriter(&buf)
			w.WriteModel(step.Header{
				Name:      tc.name + "-min.ifc",
				TimeStamp: "2020-01-01T00:00:00",
				Schema:    []string{tc.schema},
			}, entities)
			if err := w.Err(); err != nil {
				t.Fatal(err)
			}
			f, err := step.Parse(buf.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			types := map[string]bool{}
			for _, inst := range f.Instances {
				types[inst.Type] = true
			}
			for _, want := range []string{
				"IFCPROJECT", "IFCSITE", "IFCBUILDING", "IFCBUILDINGSTOREY",
				"IFCWALL", "IFCEXTRUDEDAREASOLID", "IFCSHAPEREPRESENTATION",
				"IFCPRODUCTDEFINITIONSHAPE", "IFCRELAGGREGATES",
				"IFCRELCONTAINEDINSPATIALSTRUCTURE",
			} {
				if !types[want] {
					t.Errorf("missing %s", want)
				}
			}
		})
	}
}
