package step

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Escape encodes s as the body of a STEP string literal (without the
// surrounding quotes). It follows ISO 10303-21:
//
//   - ' is doubled;
//   - \ is doubled;
//   - printable ASCII is written as is;
//   - other ASCII is written as \X\HH;
//   - BMP non-ASCII is written as \X2\HHHH\X0\;
//   - supplementary-plane characters are written as \X4\HHHHHHHH\X0\.
func Escape(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 8)
	for _, r := range s {
		switch {
		case r == '\'':
			b.WriteString("''")
		case r == '\\':
			b.WriteString(`\\`)
		case r >= 0x20 && r <= 0x7e:
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\X\%02X`, r)
		case r <= 0xffff:
			fmt.Fprintf(&b, `\X2\%04X\X0\`, r)
		default:
			fmt.Fprintf(&b, `\X4\%08X\X0\`, r)
		}
	}
	return b.String()
}

// Unescape decodes the body of a STEP string literal. It accepts the
// escapes Escape writes; an unknown escape is kept verbatim.
func Unescape(s string) string {
	if !strings.ContainsRune(s, '\\') && !strings.Contains(s, "''") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		c := s[i]
		if c == '\'' && i+1 < len(s) && s[i+1] == '\'' {
			b.WriteByte('\'')
			i += 2
			continue
		}
		if c != '\\' {
			b.WriteByte(c)
			i++
			continue
		}
		rest := s[i:]
		switch {
		case strings.HasPrefix(rest, `\\`):
			b.WriteByte('\\')
			i += 2
		case strings.HasPrefix(rest, `\X\`):
			if i+5 <= len(s) {
				var v int
				if _, err := fmt.Sscanf(s[i+3:i+5], "%02X", &v); err == nil {
					b.WriteByte(byte(v))
					i += 5
					continue
				}
			}
			b.WriteByte(c)
			i++
		case strings.HasPrefix(rest, `\X2\`):
			end := strings.Index(rest, `\X0\`)
			if end > 4 {
				units := (end - 4) / 4
				for k := 0; k < units; k++ {
					var v int
					if _, err := fmt.Sscanf(rest[4+k*4:4+k*4+4], "%04X", &v); err == nil {
						b.WriteRune(rune(v))
					}
				}
				i += end + 4
				continue
			}
			b.WriteByte(c)
			i++
		case strings.HasPrefix(rest, `\X4\`):
			end := strings.Index(rest, `\X0\`)
			if end > 4 {
				units := (end - 4) / 8
				for k := 0; k < units; k++ {
					var v int
					if _, err := fmt.Sscanf(rest[4+k*8:4+k*8+8], "%08X", &v); err == nil {
						b.WriteRune(rune(v))
					}
				}
				i += end + 4
				continue
			}
			b.WriteByte(c)
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// validUTF8 reports whether s is valid UTF-8, so a writer can fail before
// emitting bytes no reader would accept.
func validUTF8(s string) bool { return utf8.ValidString(s) }
