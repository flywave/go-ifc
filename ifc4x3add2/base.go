package ifc4x3add2

import (
	"reflect"

	"github.com/flywave/go-ifc/step"
)

// EntityBase carries the STEP instance id for every generated entity.
type EntityBase struct{ id uint32 }

// EntityID returns the STEP instance id.
func (e *EntityBase) EntityID() uint32 { return e.id }

// SetEntityID assigns the STEP instance id.
func (e *EntityBase) SetEntityID(id uint32) { e.id = id }

// ValueOf writes a select value: a defined type becomes a typed value, an
// entity stays a reference, and an absent value stays $.
func ValueOf(v IfcValue) any { return selectValue(v) }

// selectValue writes one select value.
func selectValue(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr && rv.IsNil() {
		return nil
	}
	if tv, ok := v.(interface {
		StepType() string
		StepValue() any
	}); ok {
		return step.Typed{Name: tv.StepType(), Value: tv.StepValue()}
	}
	return v
}

// selectList writes an aggregate of select values, recursing into nested
// aggregates.
func selectList(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return selectValue(v)
	}
	if rv.IsNil() {
		return nil
	}
	out := make(step.List, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		item := rv.Index(i).Interface()
		irv := reflect.ValueOf(item)
		if irv.IsValid() && irv.Kind() == reflect.Slice {
			out[i] = selectList(item)
		} else {
			out[i] = selectValue(item)
		}
	}
	return out
}

// stepList writes an aggregate, recursing into nested aggregates and
// unwrapping defined types to their STEP primitives. Entities stay refs.
func stepList(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice {
		return v
	}
	if rv.IsNil() {
		return nil
	}
	out := make(step.List, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		item := rv.Index(i).Interface()
		irv := reflect.ValueOf(item)
		if irv.IsValid() && irv.Kind() == reflect.Slice {
			out[i] = stepList(item)
			continue
		}
		if sv, ok := item.(interface{ StepValue() any }); ok {
			out[i] = sv.StepValue()
			continue
		}
		out[i] = item
	}
	return out
}
