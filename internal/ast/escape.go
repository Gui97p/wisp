package ast

import (
	"fmt"
	"strings"
)

func EscapeBytes(data []byte) string {
	var b strings.Builder
	b.Grow(len(data))
	for _, c := range data {
		switch {
		case c == '\\' || c == '"':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c >= 0x20 && c < 0x7F:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, `\x%02x`, c)
		}
	}
	return b.String()
}

func UnicodeEscape(s string, i int) (rune, int, bool) {
	if i+1 >= len(s) || s[i] != 'u' || s[i+1] != '{' {
		return 0, i, false
	}
	var value rune
	digits := 0
	j := i + 2
	for ; j < len(s) && s[j] != '}'; j++ {
		var digit rune
		switch c := s[j]; {
		case c >= '0' && c <= '9':
			digit = rune(c - '0')
		case c >= 'a' && c <= 'f':
			digit = rune(c-'a') + 10
		case c >= 'A' && c <= 'F':
			digit = rune(c-'A') + 10
		default:
			return 0, i, false
		}
		if digits == 6 {
			return 0, i, false
		}
		value = value<<4 | digit
		digits++
	}
	if j >= len(s) || digits == 0 || value > 0x10FFFF || (value >= 0xD800 && value <= 0xDFFF) {
		return 0, i, false
	}
	return value, j, true
}
