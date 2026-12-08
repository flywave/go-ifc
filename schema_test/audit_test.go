package schema_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/flywave/go-ifc/ifc2x3"
	"github.com/flywave/go-ifc/ifc4"
	"github.com/flywave/go-ifc/ifc4x1"
	"github.com/flywave/go-ifc/ifc4x2"
	"github.com/flywave/go-ifc/ifc4x3"
	"github.com/flywave/go-ifc/ifc4x3add1"
	"github.com/flywave/go-ifc/ifc4x3add2"
	"github.com/flywave/go-ifc/ifc4x3tc1"
)

// TestSchemaAudit compares every generated package's metadata with the
// committed schema manifest. The manifest is produced from the IfcOpenShell
// *-schema.cpp registration by cmd/ifcschemagen; a drift means the generated
// types no longer describe the source schema.
func TestSchemaAudit(t *testing.T) {
	cases := []struct {
		name     string
		schema   string
		sha      string
		entities any
		selects  any
		enums    any
		typedefs any
	}{
		{"ifc2x3", ifc2x3.SchemaName, ifc2x3.SourceSHA256, ifc2x3.Entities, ifc2x3.Selects, ifc2x3.Enums, ifc2x3.TypeDecls},
		{"ifc4", ifc4.SchemaName, ifc4.SourceSHA256, ifc4.Entities, ifc4.Selects, ifc4.Enums, ifc4.TypeDecls},
		{"ifc4x1", ifc4x1.SchemaName, ifc4x1.SourceSHA256, ifc4x1.Entities, ifc4x1.Selects, ifc4x1.Enums, ifc4x1.TypeDecls},
		{"ifc4x2", ifc4x2.SchemaName, ifc4x2.SourceSHA256, ifc4x2.Entities, ifc4x2.Selects, ifc4x2.Enums, ifc4x2.TypeDecls},
		{"ifc4x3", ifc4x3.SchemaName, ifc4x3.SourceSHA256, ifc4x3.Entities, ifc4x3.Selects, ifc4x3.Enums, ifc4x3.TypeDecls},
		{"ifc4x3tc1", ifc4x3tc1.SchemaName, ifc4x3tc1.SourceSHA256, ifc4x3tc1.Entities, ifc4x3tc1.Selects, ifc4x3tc1.Enums, ifc4x3tc1.TypeDecls},
		{"ifc4x3add1", ifc4x3add1.SchemaName, ifc4x3add1.SourceSHA256, ifc4x3add1.Entities, ifc4x3add1.Selects, ifc4x3add1.Enums, ifc4x3add1.TypeDecls},
		{"ifc4x3add2", ifc4x3add2.SchemaName, ifc4x3add2.SourceSHA256, ifc4x3add2.Entities, ifc4x3add2.Selects, ifc4x3add2.Enums, ifc4x3add2.TypeDecls},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join("..", "testdata", "schema", tc.name+".json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var want any
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}
			got := map[string]any{
				"Schema":       tc.schema,
				"SourceSHA256": tc.sha,
				"Entities":     tc.entities,
				"Selects":      tc.selects,
				"Enums":        tc.enums,
				"Typedefs":     tc.typedefs,
			}
			gotJSON, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var gotAny any
			if err := json.Unmarshal(gotJSON, &gotAny); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(gotAny, want) {
				t.Fatalf("metadata drifted from %s:\n%s", path, diff("", want, gotAny))
			}
		})
	}
}

func diff(path string, want, got any) string {
	if reflect.DeepEqual(want, got) {
		return ""
	}
	switch w := want.(type) {
	case map[string]any:
		g, ok := got.(map[string]any)
		if !ok {
			return fmt.Sprintf("%s: type %T, want %T", path, got, want)
		}
		for k, wv := range w {
			gv, ok := g[k]
			if !ok {
				return fmt.Sprintf("%s/%s: missing", path, k)
			}
			if d := diff(path+"/"+k, wv, gv); d != "" {
				return d
			}
		}
		for k := range g {
			if _, ok := w[k]; !ok {
				return fmt.Sprintf("%s/%s: unexpected", path, k)
			}
		}
		return ""
	case []any:
		g, ok := got.([]any)
		if !ok || len(g) != len(w) {
			return fmt.Sprintf("%s: slice length %d, want %d", path, len(g), len(w))
		}
		for i := range w {
			if d := diff(fmt.Sprintf("%s[%d]", path, i), w[i], g[i]); d != "" {
				return d
			}
		}
		return ""
	default:
		if w != got {
			return fmt.Sprintf("%s: %v, want %v", path, got, want)
		}
		return ""
	}
}
