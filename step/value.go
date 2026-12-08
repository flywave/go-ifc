// Package step implements the schema-agnostic half of IFC exchange: the
// ISO 10303-21 (STEP physical file) value model and serializer.
//
// The package knows nothing about IFC entities. A typed IFC schema (for
// example the ifc4 package) implements Entity and returns its attributes in
// STEP order; the Writer turns those into #id=TYPE(...); records.
package step

import "reflect"

// Entity is one serializable instance: an IFC entity or any other STEP
// entity. Attrs returns the entity's attributes in STEP order, supertype
// attributes first. A derived or redeclared-derived attribute is represented
// by Derived{} in its slot.
type Entity interface {
	EntityID() uint32
	SetEntityID(uint32)
	EntityType() string
	Attrs() []any
}

// Logical is EXPRESS LOGICAL: .T., .F. or .U.
type Logical uint8

const (
	LogicalFalse Logical = iota
	LogicalTrue
	LogicalUnknown
)

// Enum is an EXPRESS enumeration value, written as .NAME.
type Enum string

// Derived marks a derived or redeclared-derived attribute, written as *.
type Derived struct{}

// Typed is a typed value such as IFCLABEL('x') or IFCLENGTHMEASURE(1.).
// It is how a select of a defined type is written.
type Typed struct {
	Name  string
	Value any
}

// List is an aggregate value, written as (a,b,c). A nil List is absent ($);
// an empty List is ().
type List []any

// Raw is written verbatim. It exists for probes and for values the encoder
// does not model; callers are responsible for STEP validity.
type Raw string

// Opt dereferences an optional scalar field, returning nil for absent.
func Opt[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}

// OptEntity returns an optional entity reference, or nil for a nil pointer.
// It keeps the pointer so the value still implements Entity; the argument is
// untyped because a generated entity's Entity methods are on its pointer.
func OptEntity(p any) any {
	if p == nil {
		return nil
	}
	v := reflect.ValueOf(p)
	if v.Kind() == reflect.Ptr && v.IsNil() {
		return nil
	}
	return p
}

// OptLogical wraps an optional LOGICAL, returning nil for absent.
func OptLogical[T ~uint8](p *T) any {
	if p == nil {
		return nil
	}
	return Logical(*p)
}

// OptEnum wraps an optional enumeration, returning nil for absent.
func OptEnum[T ~string](p *T) any {
	if p == nil {
		return nil
	}
	return Enum(*p)
}

// EnumOf wraps a required enumeration.
func EnumOf[T ~string](v T) any { return Enum(v) }

// Values converts a typed slice to a List.
func Values[T any](in []T) List {
	if in == nil {
		return nil
	}
	out := make(List, len(in))
	for i := range in {
		out[i] = in[i]
	}
	return out
}

// Entities converts a typed entity slice to a List.
func Entities[T Entity](in []T) List {
	if in == nil {
		return nil
	}
	out := make(List, len(in))
	for i := range in {
		out[i] = in[i]
	}
	return out
}

// OptAny returns an optional interface value (an entity or select reference),
// or nil for a nil interface or nil pointer.
func OptAny(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return nil
	}
	return v
}

// OptBinary wraps an optional binary value.
func OptBinary[T ~string](p *T) any {
	if p == nil {
		return nil
	}
	return Binary(*p)
}
