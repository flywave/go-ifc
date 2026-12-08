// Command ifczoo writes one dummy instance of every entity in a generated
// schema package. It is an interop probe: the output exercises every Attrs
// method and can be fed to an independent STEP/IFC reader.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/flywave/go-ifc/ifc2x3"
	"github.com/flywave/go-ifc/ifc4"
	"github.com/flywave/go-ifc/ifc4x1"
	"github.com/flywave/go-ifc/ifc4x2"
	"github.com/flywave/go-ifc/ifc4x3"
	"github.com/flywave/go-ifc/ifc4x3add1"
	"github.com/flywave/go-ifc/ifc4x3add2"
	"github.com/flywave/go-ifc/ifc4x3tc1"
	"github.com/flywave/go-ifc/internal/minmodel"
	"github.com/flywave/go-ifc/internal/zoo"
	"github.com/flywave/go-ifc/step"
)

func main() {
	schema := flag.String("schema", "ifc4", "ifc2x3, ifc4, ifc4x1, ifc4x2, ifc4x3, ifc4x3tc1, ifc4x3add1, ifc4x3add2")
	out := flag.String("out", "zoo.ifc", "output file")
	min := flag.Bool("min", false, "write a minimal one-wall project instead of the entity zoo")
	flag.Parse()

	z, name := pick(*schema)
	if z.New == nil {
		fmt.Fprintf(os.Stderr, "unknown schema %q\n", *schema)
		os.Exit(2)
	}
	var entities []step.Entity
	if *min {
		entities = minmodel.Build(minmodel.Schema{New: z.New})
	} else {
		entities = zoo.Build(z).Entities
	}
	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	w := step.NewWriter(f)
	w.WriteModel(step.Header{
		Name:      *out,
		TimeStamp: "2020-01-01T00:00:00",
		Schema:    []string{name},
	}, entities)
	if err := w.Err(); err != nil {
		f.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %s, %d entities\n", *out, name, len(entities))
}

func pick(name string) (zoo.Schema, string) {
	switch name {
	case "ifc2x3":
		return zoo.Schema{Name: "ifc2x3", Entities: ifc2x3.Entities, Enums: ifc2x3.Enums, New: ifc2x3.NewEntity}, ifc2x3.SchemaName
	case "ifc4":
		return zoo.Schema{Name: "ifc4", Entities: ifc4.Entities, Enums: ifc4.Enums, New: ifc4.NewEntity}, ifc4.SchemaName
	case "ifc4x1":
		return zoo.Schema{Name: "ifc4x1", Entities: ifc4x1.Entities, Enums: ifc4x1.Enums, New: ifc4x1.NewEntity}, ifc4x1.SchemaName
	case "ifc4x2":
		return zoo.Schema{Name: "ifc4x2", Entities: ifc4x2.Entities, Enums: ifc4x2.Enums, New: ifc4x2.NewEntity}, ifc4x2.SchemaName
	case "ifc4x3":
		return zoo.Schema{Name: "ifc4x3", Entities: ifc4x3.Entities, Enums: ifc4x3.Enums, New: ifc4x3.NewEntity}, ifc4x3.SchemaName
	case "ifc4x3tc1":
		return zoo.Schema{Name: "ifc4x3tc1", Entities: ifc4x3tc1.Entities, Enums: ifc4x3tc1.Enums, New: ifc4x3tc1.NewEntity}, ifc4x3tc1.SchemaName
	case "ifc4x3add1":
		return zoo.Schema{Name: "ifc4x3add1", Entities: ifc4x3add1.Entities, Enums: ifc4x3add1.Enums, New: ifc4x3add1.NewEntity}, ifc4x3add1.SchemaName
	case "ifc4x3add2":
		return zoo.Schema{Name: "ifc4x3add2", Entities: ifc4x3add2.Entities, Enums: ifc4x3add2.Enums, New: ifc4x3add2.NewEntity}, ifc4x3add2.SchemaName
	}
	return zoo.Schema{}, ""
}
