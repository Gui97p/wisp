package analyser

import (
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
)

func stringBytes(raw string) string {
	if !strings.Contains(raw, `\`) {
		return raw
	}
	var out strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '\\' || i+1 >= len(raw) {
			out.WriteByte(raw[i])
			continue
		}
		i++
		switch raw[i] {
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case 'b':
			out.WriteByte('\b')
		case 'f':
			out.WriteByte('\f')
		case 'v':
			out.WriteByte('\v')
		case 'a':
			out.WriteByte('\a')
		case '0':
			out.WriteByte(0)
		case 'u':
			if r, end, ok := ast.UnicodeEscape(raw, i); ok {
				out.WriteRune(r)
				i = end
				continue
			}
			out.WriteByte('u')
		case 'x':
			if i+2 < len(raw) {
				hi, lo := hexDigit(raw[i+1]), hexDigit(raw[i+2])
				if hi >= 0 && lo >= 0 {
					out.WriteByte(byte(hi<<4 | lo))
					i += 2
					continue
				}
			}
			out.WriteByte('x')
		default:
			out.WriteByte(raw[i])
		}
	}
	return out.String()
}

func hexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}
