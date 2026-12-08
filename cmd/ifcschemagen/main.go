package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
)

func main() {
	in := flag.String("in", "", "IfcOpenShell *-schema.cpp file")
	out := flag.String("out", "", "output directory (package root)")
	pkg := flag.String("pkg", "", "Go package name")
	manifest := flag.String("manifest", "", "write a schema manifest JSON to this path")
	dump := flag.Bool("dump", false, "print a summary instead of generating")
	flag.Parse()

	if *in == "" {
		fmt.Fprintln(os.Stderr, "usage: ifcschemagen -in FILE [-out DIR -pkg NAME]")
		os.Exit(2)
	}
	src, err := os.ReadFile(*in)
	if err != nil {
		fatal(err)
	}
	s, err := parseSchema(string(src))
	if err != nil {
		fatal(err)
	}
	if *dump {
		fmt.Printf("schema=%s types=%d entities=%d selects=%d enums=%d typedefs=%d\n",
			s.Name, len(s.Types), countKind(s, kindEntity), countKind(s, kindSelect),
			countKind(s, kindEnum), countKind(s, kindTypeDecl))
		var selNames []string
		for _, t := range s.Types {
			if t.Kind == kindSelect {
				selNames = append(selNames, t.Name)
			}
		}
		sort.Strings(selNames)
		fmt.Println("selects:", selNames)
		if t := s.Types[1140]; t != nil {
			fmt.Printf("type[1140] name=%s kind=%v super=%d own=%d derived=%d\n", t.Name, t.Kind, t.Super, len(t.Attrs), len(t.Derived))
		}
		if t := findType(s, "IfcWall"); t != nil {
			fmt.Printf("IfcWall index=%d kind=%v own=%d derived=%d\n", t.Index, t.Kind, len(t.Attrs), len(t.Derived))
			flat := flatten(s, t.Index)
			fmt.Printf("IfcWall attrs=%d derived=%v\n", len(flat), t.Derived)
			for i, a := range flat {
				fmt.Printf("  %2d %-20s opt=%v derived=%v type=%s\n",
					i, a.Name, a.Optional, derivedAt(t, i), exprString(s, a.Type))
			}
		}
		return
	}
	if *out == "" || *pkg == "" {
		fatal(fmt.Errorf("-out and -pkg are required unless -dump is set"))
	}
	if err := generate(s, *out, *pkg, *manifest); err != nil {
		fatal(err)
	}
	fmt.Printf("generated %s: %d types\n", s.Name, len(s.Types))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func countKind(s *schema, k typeKind) int {
	n := 0
	for _, t := range s.Types {
		if t.Kind == k {
			n++
		}
	}
	return n
}

func findType(s *schema, name string) *schemaType {
	for _, t := range s.Types {
		if t.Name == name {
			return t
		}
	}
	return nil
}

func exprString(s *schema, e expr) string {
	switch e.Kind {
	case exprNamed:
		if t := s.Types[e.Named]; t != nil {
			return t.Name
		}
		return fmt.Sprintf("#%d", e.Named)
	case exprSimple:
		return e.Simple
	case exprAggregate:
		return fmt.Sprintf("%s [%d:%d] OF %s", e.Agg, e.Min, e.Max, exprString(s, *e.Elem))
	}
	return "?"
}

// flatten returns an entity's attributes, supertype first.
func flatten(s *schema, idx int) []attr {
	t := s.Types[idx]
	if t == nil {
		return nil
	}
	var out []attr
	if t.Super >= 0 && t.Super != idx {
		out = flatten(s, t.Super)
	}
	return append(out, t.Attrs...)
}

func derivedAt(t *schemaType, i int) bool {
	return i >= 0 && i < len(t.Derived) && t.Derived[i]
}

var _ = sort.Ints
