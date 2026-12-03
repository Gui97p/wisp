package lsp

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
	protocol "github.com/tliron/glsp/protocol_3_16"
)

func constantValueHover(src []byte, expr ast.Expression, info *analyser.Info) (string, *protocol.Range) {
	switch e := expr.(type) {
	case *ast.IntLiteral:
		value := big.NewInt(e.Value)
		if e.Unsigned {
			value = new(big.Int).SetUint64(uint64(e.Value))
		}
		if text := intLiteralHover(literalText(src, expr), value); text != "" {
			return text, exprRange(expr)
		}
	case *ast.CharLiteral:
		return charLiteralHover(e.Value), exprRange(expr)
	case *ast.BinaryExpr:
		if e.Synthetic || e.TypeTest {
			return "", nil
		}
		return foldedHover(expr, info)
	case *ast.UnaryExpr:
		if _, literal := e.Value.(*ast.IntLiteral); literal && e.Operator == "-" {
			return "", nil
		}
		return foldedHover(expr, info)
	}
	return "", nil
}

func literalText(src []byte, expr ast.Expression) string {
	line, col := expr.Position()
	lines := splitLines(src)
	if line < 1 || line > len(lines) || col < 1 || col > len(lines[line-1]) {
		return ""
	}
	rest := lines[line-1][col-1:]
	end := 0
	for end < len(rest) && (isIdentByte(rest[end]) || rest[end] == '.') {
		end++
	}
	return string(rest[:end])
}

func intLiteralHover(text string, value *big.Int) string {
	lower := strings.ToLower(text)
	base := ""
	switch {
	case strings.HasPrefix(lower, "0x"):
		base = "hexadecimal"
	case strings.HasPrefix(lower, "0b"):
		base = "binary"
	case strings.HasPrefix(lower, "0o"):
		base = "octal"
	}
	if base == "" && value.CmpAbs(big.NewInt(1024)) < 0 && !strings.Contains(text, "_") {
		return ""
	}
	if base == "" {
		return renderDoc(value.String(), "In "+intForms(value, "decimal")+".")
	}
	return renderDoc(value.String(), fmt.Sprintf("`%s` is written in %s. In %s.", text, base, intForms(value, base)))
}

func intForms(value *big.Int, skip string) string {
	var forms []string
	if skip != "hexadecimal" {
		forms = append(forms, "hexadecimal `0x"+strings.ToUpper(value.Text(16))+"`")
	}
	if skip != "binary" && value.BitLen() <= 16 {
		forms = append(forms, "binary `0b"+value.Text(2)+"`")
	}
	if skip != "decimal" {
		forms = append(forms, "decimal `"+value.String()+"`")
	}
	return strings.Join(forms, " and ")
}

func charLiteralHover(r rune) string {
	shown := strconv.QuoteRune(r)
	return renderDoc(strconv.Itoa(int(r)), fmt.Sprintf("The character %s, U+%04X, takes %d byte(s) in UTF-8.", shown, r, utf8Len(r)))
}

func utf8Len(r rune) int {
	switch {
	case r < 0x80:
		return 1
	case r < 0x800:
		return 2
	case r < 0x10000:
		return 3
	}
	return 4
}

func foldedHover(expr ast.Expression, info *analyser.Info) (string, *protocol.Range) {
	value, ok := info.Folded(expr)
	if !ok {
		return "", nil
	}
	doc := "A constant: the compiler works it out."
	if t, known := info.Types[expr]; known {
		doc = fmt.Sprintf("A constant of type `%s`: the compiler works it out.", analyser.TypeText(t))
	}
	switch value.Kind {
	case analyser.ConstBool:
		return renderDoc(strconv.FormatBool(value.Bool), doc), exprRange(expr)
	case analyser.ConstInt:
		if value.Int.BitLen() <= 64 && value.Int.CmpAbs(big.NewInt(255)) > 0 {
			doc += " In " + intForms(value.Int, "decimal") + "."
		}
		return renderDoc(value.Int.String(), doc), exprRange(expr)
	}
	return "", nil
}
