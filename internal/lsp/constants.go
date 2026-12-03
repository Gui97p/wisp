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
		if e.Value >= 0x20 && e.Value < 0x7F {
			return "", nil
		}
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
	switch {
	case strings.HasPrefix(lower, "0x"), strings.HasPrefix(lower, "0b"), strings.HasPrefix(lower, "0o"):
		return renderHover(value.String())
	case value.CmpAbs(big.NewInt(1024)) >= 0 || strings.Contains(text, "_"):
		return renderHover("0x" + strings.ToUpper(value.Text(16)))
	}
	return ""
}

func charLiteralHover(r rune) string {
	return renderHover(fmt.Sprintf("%d  U+%04X", r, r))
}

func foldedHover(expr ast.Expression, info *analyser.Info) (string, *protocol.Range) {
	value, ok := info.Folded(expr)
	if !ok {
		return "", nil
	}
	switch value.Kind {
	case analyser.ConstBool:
		return renderHover(strconv.FormatBool(value.Bool)), exprRange(expr)
	case analyser.ConstInt:
		return renderHover(value.Int.String()), exprRange(expr)
	}
	return "", nil
}
