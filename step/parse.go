package step

import (
	"fmt"
	"strconv"
	"strings"
)

// Ref is a #id reference.
type Ref struct{ ID uint32 }

// Binary is a STEP binary literal, kept as its digits.
type Binary string

// Instance is one parsed STEP record.
type Instance struct {
	ID   uint32
	Type string
	Args []any
}

// File is a parsed STEP file. It is intentionally small: enough to inspect
// what a writer emitted, not a full IFC reader.
type File struct {
	Schema    string
	Instances []*Instance
	ByID      map[uint32]*Instance
}

type parser struct {
	src []byte
	pos int
}

// Parse parses a STEP/SPF document.
func Parse(src []byte) (*File, error) {
	p := &parser{src: src}
	return p.file()
}

// ParseString parses a STEP/SPF document from a string.
func ParseString(s string) (*File, error) { return Parse([]byte(s)) }

func (p *parser) file() (*File, error) {
	if err := p.expectWord("ISO-10303-21"); err != nil {
		return nil, err
	}
	if err := p.expect(';'); err != nil {
		return nil, err
	}
	if err := p.expectWord("HEADER"); err != nil {
		return nil, err
	}
	if err := p.expect(';'); err != nil {
		return nil, err
	}
	f := &File{ByID: map[uint32]*Instance{}}
	for {
		p.skipSpace()
		word, err := p.word()
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(word, "ENDSEC") {
			if err := p.expect(';'); err != nil {
				return nil, err
			}
			break
		}
		args, err := p.args()
		if err != nil {
			return nil, err
		}
		if err := p.expect(';'); err != nil {
			return nil, err
		}
		if strings.EqualFold(word, "FILE_SCHEMA") && len(args) > 0 {
			if list, ok := args[0].(List); ok && len(list) > 0 {
				if s, ok := list[0].(string); ok {
					f.Schema = s
				}
			}
		}
	}
	if err := p.expectWord("DATA"); err != nil {
		return nil, err
	}
	if err := p.expect(';'); err != nil {
		return nil, err
	}
	for {
		p.skipSpace()
		if p.eof() {
			return nil, fmt.Errorf("step: missing ENDSEC")
		}
		if p.peek() == 'E' || p.peek() == 'e' {
			word, err := p.word()
			if err != nil {
				return nil, err
			}
			if !strings.EqualFold(word, "ENDSEC") {
				return nil, fmt.Errorf("step: unexpected %q in DATA at %d", word, p.pos)
			}
			if err := p.expect(';'); err != nil {
				return nil, err
			}
			break
		}
		inst, err := p.instance()
		if err != nil {
			return nil, err
		}
		if _, dup := f.ByID[inst.ID]; dup {
			return nil, fmt.Errorf("step: duplicate instance #%d", inst.ID)
		}
		f.ByID[inst.ID] = inst
		f.Instances = append(f.Instances, inst)
	}
	if err := p.expectWord("END-ISO-10303-21"); err != nil {
		return nil, err
	}
	if err := p.expect(';'); err != nil {
		return nil, err
	}
	return f, nil
}

func (p *parser) instance() (*Instance, error) {
	if err := p.expect('#'); err != nil {
		return nil, err
	}
	id, err := p.uint()
	if err != nil {
		return nil, err
	}
	if err := p.expect('='); err != nil {
		return nil, err
	}
	name, err := p.word()
	if err != nil {
		return nil, err
	}
	args, err := p.args()
	if err != nil {
		return nil, err
	}
	if err := p.expect(';'); err != nil {
		return nil, err
	}
	return &Instance{ID: uint32(id), Type: strings.ToUpper(name), Args: args}, nil
}

func (p *parser) args() ([]any, error) {
	if err := p.expect('('); err != nil {
		return nil, err
	}
	var out []any
	p.skipSpace()
	if p.peek() == ')' {
		p.pos++
		return out, nil
	}
	for {
		v, err := p.value()
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		p.skipSpace()
		switch p.peek() {
		case ',':
			p.pos++
		case ')':
			p.pos++
			return out, nil
		default:
			return nil, fmt.Errorf("step: expected ',' or ')' at %d", p.pos)
		}
	}
}

func (p *parser) value() (any, error) {
	p.skipSpace()
	if p.eof() {
		return nil, fmt.Errorf("step: unexpected end of input")
	}
	switch c := p.peek(); {
	case c == '$':
		p.pos++
		return nil, nil
	case c == '*':
		p.pos++
		return Derived{}, nil
	case c == '#':
		p.pos++
		id, err := p.uint()
		if err != nil {
			return nil, err
		}
		return Ref{ID: uint32(id)}, nil
	case c == '\'':
		return p.str()
	case c == '.' && p.pos+1 < len(p.src) && p.src[p.pos+1] >= '0' && p.src[p.pos+1] <= '9':
		return p.number()
	case c == '.':
		p.pos++
		start := p.pos
		for !p.eof() && p.peek() != '.' {
			p.pos++
		}
		if p.eof() {
			return nil, fmt.Errorf("step: unterminated enum")
		}
		name := string(p.src[start:p.pos])
		p.pos++
		switch strings.ToUpper(name) {
		case "T":
			return true, nil
		case "F":
			return false, nil
		case "U":
			return LogicalUnknown, nil
		}
		return Enum(strings.ToUpper(name)), nil
	case c == '"':
		p.pos++
		start := p.pos
		for !p.eof() && p.peek() != '"' {
			p.pos++
		}
		if p.eof() {
			return nil, fmt.Errorf("step: unterminated binary")
		}
		b := Binary(string(p.src[start:p.pos]))
		p.pos++
		return b, nil
	case c == '(':
		args, err := p.args()
		if err != nil {
			return nil, err
		}
		return List(args), nil
	case c == '+' || c == '-' || (c >= '0' && c <= '9') || c == '.':
		return p.number()
	default:
		name, err := p.word()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.peek() == '(' {
			args, err := p.args()
			if err != nil {
				return nil, err
			}
			var inner any
			switch len(args) {
			case 0:
				inner = nil
			case 1:
				inner = args[0]
			default:
				inner = List(args)
			}
			return Typed{Name: strings.ToUpper(name), Value: inner}, nil
		}
		return Raw(name), nil
	}
}

func (p *parser) str() (string, error) {
	if err := p.expect('\''); err != nil {
		return "", err
	}
	var b strings.Builder
	for {
		if p.eof() {
			return "", fmt.Errorf("step: unterminated string")
		}
		c := p.peek()
		p.pos++
		if c == '\'' {
			if !p.eof() && p.peek() == '\'' {
				b.WriteByte('\'')
				p.pos++
				continue
			}
			return Unescape(b.String()), nil
		}
		b.WriteByte(c)
	}
}

func (p *parser) number() (any, error) {
	start := p.pos
	if p.peek() == '+' || p.peek() == '-' {
		p.pos++
	}
	for !p.eof() {
		c := p.peek()
		if (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
			p.pos++
			continue
		}
		break
	}
	text := string(p.src[start:p.pos])
	if strings.ContainsAny(text, ".eE") {
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("step: bad real %q at %d", text, start)
		}
		return f, nil
	}
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("step: bad integer %q at %d", text, start)
	}
	return n, nil
}

func (p *parser) word() (string, error) {
	p.skipSpace()
	start := p.pos
	for !p.eof() {
		c := p.peek()
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '-' {
			p.pos++
			continue
		}
		break
	}
	if start == p.pos {
		return "", fmt.Errorf("step: expected keyword at %d", p.pos)
	}
	return string(p.src[start:p.pos]), nil
}

func (p *parser) uint() (uint64, error) {
	start := p.pos
	for !p.eof() && p.peek() >= '0' && p.peek() <= '9' {
		p.pos++
	}
	if start == p.pos {
		return 0, fmt.Errorf("step: expected digits at %d", p.pos)
	}
	return strconv.ParseUint(string(p.src[start:p.pos]), 10, 32)
}

func (p *parser) expect(c byte) error {
	p.skipSpace()
	if p.eof() || p.peek() != c {
		return fmt.Errorf("step: expected %q at %d", c, p.pos)
	}
	p.pos++
	return nil
}

func (p *parser) expectWord(w string) error {
	p.skipSpace()
	start := p.pos
	got, err := p.word()
	if err != nil {
		return err
	}
	if !strings.EqualFold(got, w) {
		return fmt.Errorf("step: expected %q at %d, got %q", w, start, got)
	}
	return nil
}

func (p *parser) skipSpace() {
	for !p.eof() {
		c := p.peek()
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			p.pos++
			continue
		}
		if c == '/' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '*' {
			p.pos += 2
			for p.pos+1 < len(p.src) && !(p.src[p.pos] == '*' && p.src[p.pos+1] == '/') {
				p.pos++
			}
			p.pos += 2
			continue
		}
		break
	}
}

func (p *parser) peek() byte { return p.src[p.pos] }
func (p *parser) eof() bool  { return p.pos >= len(p.src) }
