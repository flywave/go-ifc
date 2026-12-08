// Package zoo builds one dummy instance of every entity in a generated schema
// package. It is used by the schema tests and by cmd/ifczoo to exercise every
// Attrs method against the STEP writer.
package zoo

import (
	"reflect"
	"sort"

	"github.com/flywave/go-ifc/step"
)

// Schema is the subset of a generated package the zoo needs.
type Schema struct {
	Name     string
	Entities any
	Enums    map[string][]string
	New      func(string) step.Entity
}

// Built is the result of Build.
type Built struct {
	Names    []string
	Counts   map[string]int
	Entities []step.Entity
}

// Build instantiates every entity with dummy attribute values. Entity
// references and selects are left absent, so the output exercises attribute
// encoding without requiring a semantically complete model.
func Build(z Schema) Built {
	rv := reflect.ValueOf(z.Entities)
	names := make([]string, 0, rv.Len())
	counts := make(map[string]int, rv.Len())
	for _, key := range rv.MapKeys() {
		name := key.String()
		counts[name] = rv.MapIndex(key).FieldByName("Attrs").Len()
		names = append(names, name)
	}
	sort.Strings(names)

	entities := make([]step.Entity, 0, len(names))
	for i, name := range names {
		e := z.New(name)
		if e == nil {
			continue
		}
		Fill(reflect.ValueOf(e).Elem(), z.Enums)
		e.SetEntityID(uint32(i + 1))
		entities = append(entities, e)
	}
	return Built{Names: names, Counts: counts, Entities: entities}
}

// Fill sets a dummy value on every exported field.
func Fill(v reflect.Value, enums map[string][]string) {
	if !v.IsValid() {
		return
	}
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		if field.Anonymous && field.Type.Name() == "EntityBase" {
			continue
		}
		fillValue(v.Field(i), enums)
	}
}

func fillValue(v reflect.Value, enums map[string][]string) {
	if !v.IsValid() || !v.CanSet() {
		return
	}
	t := v.Type()
	switch t.Kind() {
	case reflect.Ptr:
		if v.IsNil() {
			v.Set(reflect.New(t.Elem()))
		}
		fillValue(v.Elem(), enums)
	case reflect.Slice:
		if v.IsNil() {
			v.Set(reflect.MakeSlice(t, 1, 1))
		}
		fillValue(v.Index(0), enums)
	case reflect.String:
		if values := enums[t.Name()]; len(values) > 0 {
			for _, s := range values {
				if s != "" {
					v.SetString(s)
					return
				}
			}
		}
		if t.Name() == "IfcBinary" {
			v.SetString("0F")
			return
		}
		v.SetString("x")
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(2)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(1)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Interface:
		// Optional and required references are left absent.
	}
}
