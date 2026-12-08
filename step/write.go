package step

import (
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
)

// Writer serializes STEP entities. It records the first write error and
// makes later writes no-ops, so a caller can check Err once at the end.
type Writer struct {
	w   io.Writer
	err error
}

// NewWriter returns a Writer over w.
func NewWriter(w io.Writer) *Writer { return &Writer{w: w} }

// Err returns the first write or encoding error.
func (w *Writer) Err() error { return w.err }

func (w *Writer) write(s string) {
	if w.err != nil {
		return
	}
	_, w.err = io.WriteString(w.w, s)
}

// WriteHeader writes the ISO-10303-21 envelope up to and including DATA.
func (w *Writer) WriteHeader(h Header) {
	h = h.normalized()
	w.write("ISO-10303-21;\nHEADER;\n")
	w.write("FILE_DESCRIPTION(")
	w.value(List(stringsToAny(h.Description)))
	w.write(",'2;1');\n")
	w.write("FILE_NAME(")
	w.quote(h.Name)
	w.write(",")
	w.quote(h.TimeStamp)
	w.write(",")
	w.value(List(stringsToAny(h.Author)))
	w.write(",")
	w.value(List(stringsToAny(h.Organization)))
	w.write(",")
	w.quote(h.PreprocessorVersion)
	w.write(",")
	w.quote(h.OriginatingSystem)
	w.write(",")
	w.quote(h.Authorization)
	w.write(");\n")
	w.write("FILE_SCHEMA(")
	w.value(List(stringsToAny(h.Schema)))
	w.write(");\nENDSEC;\nDATA;\n")
}

// WriteEntity writes one #id=TYPE(...); record.
func (w *Writer) WriteEntity(e Entity) {
	if e == nil {
		w.fail(fmt.Errorf("step: nil entity"))
		return
	}
	id := e.EntityID()
	if id == 0 {
		w.fail(fmt.Errorf("step: entity %s has no id", e.EntityType()))
		return
	}
	name := e.EntityType()
	if name == "" {
		w.fail(fmt.Errorf("step: entity #%d has no type", id))
		return
	}
	w.write("#")
	w.write(strconv.FormatUint(uint64(id), 10))
	w.write("=")
	w.write(strings.ToUpper(name))
	w.write("(")
	attrs := e.Attrs()
	for i, a := range attrs {
		if i > 0 {
			w.write(",")
		}
		w.value(a)
	}
	w.write(");\n")
}

// WriteModel writes the header, every entity in the given order, and the
// trailer.
func (w *Writer) WriteModel(h Header, entities []Entity) {
	w.WriteHeader(h)
	for _, e := range entities {
		w.WriteEntity(e)
	}
	w.write("ENDSEC;\nEND-ISO-10303-21;\n")
}

func (w *Writer) fail(err error) {
	if w.err == nil {
		w.err = err
	}
}

func (w *Writer) quote(s string) {
	if !validUTF8(s) {
		w.fail(fmt.Errorf("step: string is not valid UTF-8"))
		return
	}
	w.write("'")
	w.write(Escape(s))
	w.write("'")
}

func (w *Writer) real(f float64) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		w.fail(fmt.Errorf("step: non-finite real %v", f))
		return
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	s = strings.Replace(s, "e", "E", 1)
	if !strings.ContainsAny(s, ".E") {
		s += "."
	} else if i := strings.IndexByte(s, 'E'); i >= 0 && !strings.Contains(s[:i], ".") {
		s = s[:i] + "." + s[i:]
	}
	w.write(s)
}

func (w *Writer) value(v any) {
	switch x := v.(type) {
	case nil:
		w.write("$")
	case Derived:
		w.write("*")
	case Raw:
		w.write(string(x))
	case Binary:
		w.write("\"")
		w.write(string(x))
		w.write("\"")
	case string:
		w.quote(x)
	case *string:
		if x == nil {
			w.write("$")
		} else {
			w.quote(*x)
		}
	case bool:
		if x {
			w.write(".T.")
		} else {
			w.write(".F.")
		}
	case *bool:
		if x == nil {
			w.write("$")
		} else if *x {
			w.write(".T.")
		} else {
			w.write(".F.")
		}
	case Logical:
		switch x {
		case LogicalTrue:
			w.write(".T.")
		case LogicalFalse:
			w.write(".F.")
		default:
			w.write(".U.")
		}
	case Enum:
		w.write(".")
		w.write(strings.ToUpper(string(x)))
		w.write(".")
	case *Enum:
		if x == nil {
			w.write("$")
		} else {
			w.value(*x)
		}
	case int:
		w.write(strconv.FormatInt(int64(x), 10))
	case int8:
		w.write(strconv.FormatInt(int64(x), 10))
	case int16:
		w.write(strconv.FormatInt(int64(x), 10))
	case int32:
		w.write(strconv.FormatInt(int64(x), 10))
	case int64:
		w.write(strconv.FormatInt(x, 10))
	case uint:
		w.write(strconv.FormatUint(uint64(x), 10))
	case uint8:
		w.write(strconv.FormatUint(uint64(x), 10))
	case uint16:
		w.write(strconv.FormatUint(uint64(x), 10))
	case uint32:
		w.write(strconv.FormatUint(uint64(x), 10))
	case uint64:
		w.write(strconv.FormatUint(x, 10))
	case float32:
		w.real(float64(x))
	case float64:
		w.real(x)
	case *float64:
		if x == nil {
			w.write("$")
		} else {
			w.real(*x)
		}
	case Ref:
		w.write("#")
		w.write(strconv.FormatUint(uint64(x.ID), 10))
	case Entity:
		if x.EntityID() == 0 {
			w.fail(fmt.Errorf("step: reference to %s with no id", x.EntityType()))
			return
		}
		w.write("#")
		w.write(strconv.FormatUint(uint64(x.EntityID()), 10))
	case List:
		if x == nil {
			w.write("$")
			return
		}
		w.write("(")
		for i, item := range x {
			if i > 0 {
				w.write(",")
			}
			w.value(item)
		}
		w.write(")")
	case []any:
		w.value(List(x))
	case Typed:
		w.write(strings.ToUpper(x.Name))
		w.write("(")
		w.value(x.Value)
		w.write(")")
	default:
		// A defined type (IfcLabel, IfcLengthMeasure, ...) has the underlying
		// kind of its EXPRESS primitive. Reflection keeps the generated schema
		// from converting every attribute by hand.
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.String:
			w.quote(rv.String())
		case reflect.Bool:
			if rv.Bool() {
				w.write(".T.")
			} else {
				w.write(".F.")
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			w.write(strconv.FormatInt(rv.Int(), 10))
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			w.write(strconv.FormatUint(rv.Uint(), 10))
		case reflect.Float32, reflect.Float64:
			w.real(rv.Float())
		default:
			w.fail(fmt.Errorf("step: unsupported value type %T", v))
		}
	}
}

func stringsToAny(in []string) []any {
	out := make([]any, len(in))
	for i := range in {
		out[i] = in[i]
	}
	return out
}
