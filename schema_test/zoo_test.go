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
	"github.com/flywave/go-ifc/internal/zoo"
	"github.com/flywave/go-ifc/step"
)

func TestEntityZoo(t *testing.T) {
	cases := []zoo.Schema{
		{Name: "ifc2x3", Entities: ifc2x3.Entities, Enums: ifc2x3.Enums, New: ifc2x3.NewEntity},
		{Name: "ifc4", Entities: ifc4.Entities, Enums: ifc4.Enums, New: ifc4.NewEntity},
		{Name: "ifc4x1", Entities: ifc4x1.Entities, Enums: ifc4x1.Enums, New: ifc4x1.NewEntity},
		{Name: "ifc4x2", Entities: ifc4x2.Entities, Enums: ifc4x2.Enums, New: ifc4x2.NewEntity},
		{Name: "ifc4x3", Entities: ifc4x3.Entities, Enums: ifc4x3.Enums, New: ifc4x3.NewEntity},
		{Name: "ifc4x3tc1", Entities: ifc4x3tc1.Entities, Enums: ifc4x3tc1.Enums, New: ifc4x3tc1.NewEntity},
		{Name: "ifc4x3add1", Entities: ifc4x3add1.Entities, Enums: ifc4x3add1.Enums, New: ifc4x3add1.NewEntity},
		{Name: "ifc4x3add2", Entities: ifc4x3add2.Entities, Enums: ifc4x3add2.Enums, New: ifc4x3add2.NewEntity},
	}
	schemas := []string{
		ifc2x3.SchemaName, ifc4.SchemaName, ifc4x1.SchemaName, ifc4x2.SchemaName,
		ifc4x3.SchemaName, ifc4x3tc1.SchemaName, ifc4x3add1.SchemaName, ifc4x3add2.SchemaName,
	}
	for i, z := range cases {
		z := z
		schema := schemas[i]
		t.Run(z.Name, func(t *testing.T) {
			built := zoo.Build(z)
			var buf bytes.Buffer
			w := step.NewWriter(&buf)
			w.WriteModel(step.Header{
				Name:      z.Name + ".ifc",
				TimeStamp: "2020-01-01T00:00:00",
				Schema:    []string{schema},
			}, built.Entities)
			if err := w.Err(); err != nil {
				t.Fatal(err)
			}
			f, err := step.Parse(buf.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			if len(f.Instances) != len(built.Names) {
				t.Fatalf("parsed %d instances, want %d", len(f.Instances), len(built.Names))
			}
			for i, name := range built.Names {
				inst := f.ByID[uint32(i+1)]
				if inst == nil {
					t.Fatalf("%s: instance #%d missing", name, i+1)
				}
				if inst.Type != strings.ToUpper(name) {
					t.Errorf("%s: type %s", name, inst.Type)
				}
				if len(inst.Args) != built.Counts[name] {
					t.Errorf("%s: %d args, metadata says %d", name, len(inst.Args), built.Counts[name])
				}
			}
		})
	}
}
