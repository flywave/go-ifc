package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

type typeKind int

const (
	kindUnknown typeKind = iota
	kindEntity
	kindTypeDecl
	kindSelect
	kindEnum
)

type exprKind int

const (
	exprNamed exprKind = iota
	exprSimple
	exprAggregate
)

type expr struct {
	Kind   exprKind
	Named  int
	Simple string
	Agg    string
	Min    int
	Max    int
	Elem   *expr
}

type attr struct {
	Name     string
	Type     expr
	Optional bool
}

type schemaType struct {
	Index    int
	Name     string
	Kind     typeKind
	Abstract bool
	Super    int // -1 when none
	Attrs    []attr
	Derived  []bool
	Base     expr
	Members  []int
	Values   []string
}

type schema struct {
	Name         string
	SourceSHA256 string
	Strings      []string
	Types        map[int]*schemaType
	Max          int
}

func (s *schema) typeAt(i int) *schemaType { return s.Types[i] }

func (s *schema) nameAt(i int) string {
	if i < 0 || i >= len(s.Strings) {
		return ""
	}
	return s.Strings[i]
}

// parseSchema reads one IfcOpenShell *-schema.cpp registration file.
func parseSchema(src string) (*schema, error) {
	stringsList, err := parseStrings(src)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(src))
	s := &schema{
		SourceSHA256: hex.EncodeToString(sum[:]),
		Strings:      stringsList,
		Types:        map[int]*schemaType{},
	}
	if err := s.parseTypes(src); err != nil {
		return nil, err
	}
	if err := s.parseAttributes(src); err != nil {
		return nil, err
	}
	s.Name = parseSchemaName(src, s)
	if s.Name == "" {
		return nil, fmt.Errorf("schema name not found")
	}
	return s, nil
}

func parseStrings(src string) ([]string, error) {
	marker := "const std::string strings[] = {"
	start := strings.Index(src, marker)
	if start < 0 {
		return nil, fmt.Errorf("strings array not found")
	}
	start += len(marker)
	depth := 1
	var out []string
	for i := start; i < len(src); i++ {
		switch src[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return out, nil
			}
		case '"':
			j := i + 1
			var b strings.Builder
			for j < len(src) && src[j] != '"' {
				if src[j] == '\\' && j+1 < len(src) {
					j++
				}
				b.WriteByte(src[j])
				j++
			}
			if j >= len(src) {
				return nil, fmt.Errorf("unterminated string at %d", i)
			}
			out = append(out, b.String())
			i = j
		}
	}
	return nil, fmt.Errorf("unterminated strings array")
}

func (s *schema) parseTypes(src string) error {
	pos := 0
	for {
		i := strings.Index(src[pos:], "_types[")
		if i < 0 {
			return nil
		}
		i += pos
		// A registration starts a line; a nested reference does not.
		wordStart := i
		for wordStart > 0 && isIdentByte(src[wordStart-1]) {
			wordStart--
		}
		lineStart := strings.LastIndexByte(src[:wordStart], '\n') + 1
		if strings.TrimSpace(src[lineStart:wordStart]) != "" {
			pos = i + 1
			continue
		}
		// Find the assignment after the closing ].
		close := strings.IndexByte(src[i:], ']')
		if close < 0 {
			return nil
		}
		close += i
		idx, err := strconv.Atoi(strings.TrimSpace(src[i+len("_types[") : close]))
		if err != nil {
			pos = close
			continue
		}
		after := src[close+1:]
		trimmed := strings.TrimLeft(after, " \t\r\n")
		if !strings.HasPrefix(trimmed, "=") {
			pos = close + 1
			continue
		}
		eq := close + 1 + (len(after) - len(trimmed))
		rest := strings.TrimSpace(src[eq+1:])
		if !strings.HasPrefix(rest, "new ") {
			pos = close
			continue
		}
		rest = strings.TrimSpace(rest[len("new "):])
		kindWord := rest
		if j := strings.IndexAny(kindWord, "( \t\r\n"); j >= 0 {
			kindWord = kindWord[:j]
		}
		open := strings.IndexByte(rest, '(')
		if open < 0 {
			return nil
		}
		content, _, ok := balanced(rest, open)
		if !ok {
			return nil
		}
		t, err := s.parseType(kindWord, content)
		if err != nil {
			return fmt.Errorf("type %d: %w", idx, err)
		}
		t.Index = idx
		s.Types[idx] = t
		if idx > s.Max {
			s.Max = idx
		}
		pos = close + 1
	}
}

func (s *schema) parseType(kindWord, content string) (*schemaType, error) {
	args := splitTop(content, ',')
	switch kindWord {
	case "entity":
		if len(args) < 4 {
			return nil, fmt.Errorf("entity args %d", len(args))
		}
		name := s.stringArg(args[0])
		abstract := strings.TrimSpace(args[1]) == "true"
		idx, _ := strconv.Atoi(strings.TrimSpace(args[2]))
		super := -1
		if strings.Contains(args[3], "IFC") {
			if m := lastInt(args[3]); m >= 0 {
				super = m
			}
		}
		return &schemaType{Name: name, Kind: kindEntity, Abstract: abstract, Super: super, Index: idx}, nil
	case "type_declaration":
		if len(args) < 3 {
			return nil, fmt.Errorf("type_declaration args %d", len(args))
		}
		name := s.stringArg(args[0])
		base, err := parseExpr(args[2])
		if err != nil {
			return nil, err
		}
		return &schemaType{Name: name, Kind: kindTypeDecl, Base: *base}, nil
	case "select_type":
		if len(args) < 3 {
			return nil, fmt.Errorf("select_type args %d", len(args))
		}
		name := s.stringArg(args[0])
		return &schemaType{Name: name, Kind: kindSelect, Members: allInts(args[2])}, nil
	case "enumeration_type":
		if len(args) < 3 {
			return nil, fmt.Errorf("enumeration_type args %d", len(args))
		}
		name := s.stringArg(args[0])
		var values []string
		for _, n := range allStrings(args[2]) {
			values = append(values, s.nameAt(n))
		}
		return &schemaType{Name: name, Kind: kindEnum, Values: values}, nil
	}
	return nil, fmt.Errorf("unsupported type kind %q", kindWord)
}

func (s *schema) parseAttributes(src string) error {
	pos := 0
	for {
		i := strings.Index(src[pos:], "((entity *)")
		if i < 0 {
			return nil
		}
		i += pos
		idx := -1
		if j := strings.Index(src[i:], "_types["); j >= 0 {
			rest := src[i+j+len("_types["):]
			if k := strings.IndexByte(rest, ']'); k >= 0 {
				idx, _ = strconv.Atoi(strings.TrimSpace(rest[:k]))
			}
		}
		if idx < 0 {
			pos = i + 1
			continue
		}
		call := strings.Index(src[i:], "->set_attributes")
		if call < 0 {
			pos = i + 1
			continue
		}
		call += i
		open := strings.IndexByte(src[call:], '(')
		if open < 0 {
			return nil
		}
		open += call
		content, end, ok := balanced(src, open)
		if !ok {
			return fmt.Errorf("unbalanced set_attributes at %d", i)
		}
		args := splitTop(content, ',')
		// The two arguments are brace blocks; splitTop keeps each whole.
		if len(args) < 2 {
			return fmt.Errorf("set_attributes at %d has %d args", i, len(args))
		}
		attrs, err := s.parseAttrList(args[0])
		if err != nil {
			return err
		}
		derived := parseBoolList(args[1])
		t := s.Types[idx]
		if t == nil {
			return fmt.Errorf("attributes for unknown type %d", idx)
		}
		t.Attrs = attrs
		t.Derived = derived
		pos = end
	}
}

func (s *schema) parseAttrList(block string) ([]attr, error) {
	block = strings.TrimSpace(block)
	if block == "{}" || block == "" {
		return nil, nil
	}
	if !strings.HasPrefix(block, "{") || !strings.HasSuffix(block, "}") {
		return nil, fmt.Errorf("bad attribute block %q", block)
	}
	inner := block[1 : len(block)-1]
	var out []attr
	for _, item := range splitTop(inner, ',') {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		rest := strings.TrimPrefix(item, "new attribute")
		open := strings.IndexByte(rest, '(')
		if open < 0 {
			return nil, fmt.Errorf("bad attribute %q", item)
		}
		content, _, ok := balanced(rest, open)
		if !ok {
			return nil, fmt.Errorf("unbalanced attribute %q", item)
		}
		args := splitTop(content, ',')
		if len(args) < 3 {
			return nil, fmt.Errorf("attribute args %d in %q", len(args), item)
		}
		name := s.stringArg(args[0])
		expr, err := parseExpr(args[1])
		if err != nil {
			return nil, err
		}
		out = append(out, attr{
			Name:     name,
			Type:     *expr,
			Optional: strings.TrimSpace(args[2]) == "true",
		})
	}
	return out, nil
}

func parseExpr(s string) (*expr, error) {
	s = strings.TrimSpace(s)
	switch {
	case strings.HasPrefix(s, "new named_type"):
		open := strings.IndexByte(s, '(')
		content, _, ok := balanced(s, open)
		if !ok {
			return nil, fmt.Errorf("bad named_type %q", s)
		}
		n := lastInt(content)
		if n < 0 {
			return nil, fmt.Errorf("bad named_type index %q", content)
		}
		return &expr{Kind: exprNamed, Named: n}, nil
	case strings.HasPrefix(s, "new simple_type"):
		open := strings.IndexByte(s, '(')
		content, _, ok := balanced(s, open)
		if !ok {
			return nil, fmt.Errorf("bad simple_type %q", s)
		}
		name := strings.TrimSpace(content)
		name = strings.TrimPrefix(name, "simple_type::")
		name = strings.TrimSuffix(name, "_type")
		return &expr{Kind: exprSimple, Simple: name}, nil
	case strings.HasPrefix(s, "new aggregation_type"):
		open := strings.IndexByte(s, '(')
		content, _, ok := balanced(s, open)
		if !ok {
			return nil, fmt.Errorf("bad aggregation_type %q", s)
		}
		args := splitTop(content, ',')
		if len(args) < 4 {
			return nil, fmt.Errorf("aggregation args %d", len(args))
		}
		kind := strings.TrimSpace(args[0])
		kind = strings.TrimPrefix(kind, "aggregation_type::")
		kind = strings.TrimSuffix(kind, "_type")
		mn, _ := strconv.Atoi(strings.TrimSpace(args[1]))
		mx, _ := strconv.Atoi(strings.TrimSpace(args[2]))
		elem, err := parseExpr(strings.Join(args[3:], ","))
		if err != nil {
			return nil, err
		}
		return &expr{Kind: exprAggregate, Agg: kind, Min: mn, Max: mx, Elem: elem}, nil
	case strings.HasPrefix(s, "IFC") || strings.HasPrefix(s, "Ifc"):
		n := lastInt(s)
		if n < 0 {
			return nil, fmt.Errorf("bad named type %q", s)
		}
		return &expr{Kind: exprNamed, Named: n}, nil
	}
	return nil, fmt.Errorf("unsupported type expression %q", s)
}

func parseSchemaName(src string, s *schema) string {
	i := strings.LastIndex(src, "return new schema_definition(")
	if i < 0 {
		return ""
	}
	open := strings.IndexByte(src[i:], '(')
	if open < 0 {
		return ""
	}
	content, _, ok := balanced(src[i:], open)
	if !ok {
		return ""
	}
	args := splitTop(content, ',')
	if len(args) == 0 {
		return ""
	}
	n := lastInt(args[0])
	return s.nameAt(n)
}

func (s *schema) stringArg(arg string) string {
	n := lastInt(strings.TrimSpace(arg))
	return s.nameAt(n)
}

// balanced returns the content between the opening parenthesis at start and
// its matching close, and the index just past the close.
func balanced(s string, start int) (string, int, bool) {
	if start < 0 || start >= len(s) || s[start] != '(' {
		return "", 0, false
	}
	depth := 0
	inString := false
	for i := start; i < len(s); i++ {
		c := s[i]
		if inString {
			if c == '\\' {
				i++
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[start+1 : i], i + 1, true
			}
		}
	}
	return "", 0, false
}

// splitTop splits s on sep at nesting depth zero.
func splitTop(s string, sep byte) []string {
	var out []string
	depth := 0
	inString := false
	last := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inString {
			if c == '\\' {
				i++
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '(', '{', '[':
			depth++
		case ')', '}', ']':
			depth--
		default:
			if c == sep && depth == 0 {
				out = append(out, s[last:i])
				last = i + 1
			}
		}
	}
	out = append(out, s[last:])
	return out
}

func allInts(s string) []int {
	var out []int
	for {
		i := strings.Index(s, "_types[")
		if i < 0 {
			break
		}
		rest := s[i+len("_types["):]
		close := strings.IndexByte(rest, ']')
		if close < 0 {
			break
		}
		if n, err := strconv.Atoi(strings.TrimSpace(rest[:close])); err == nil {
			out = append(out, n)
		}
		s = rest[close+1:]
	}
	return out
}

func allStrings(s string) []int {
	var out []int
	for {
		i := strings.Index(s, "strings[")
		if i < 0 {
			break
		}
		rest := s[i+len("strings["):]
		close := strings.IndexByte(rest, ']')
		if close < 0 {
			break
		}
		if n, err := strconv.Atoi(strings.TrimSpace(rest[:close])); err == nil {
			out = append(out, n)
		}
		s = rest[close+1:]
	}
	return out
}

func lastInt(s string) int {
	last := -1
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			j := i
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			n, err := strconv.Atoi(s[i:j])
			if err == nil {
				last = n
			}
			i = j - 1
		}
	}
	return last
}

func parseBoolList(s string) []bool {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "{") || !strings.HasSuffix(s, "}") {
		return nil
	}
	parts := splitTop(s[1:len(s)-1], ',')
	out := make([]bool, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p) == "true")
	}
	return out
}

func isIdentByte(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
