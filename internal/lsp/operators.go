package lsp

import (
	"fmt"
	"strings"

	protocol "github.com/tliron/glsp/protocol_3_16"

	"github.com/Gui97p/wisp/internal/analyser"
	"github.com/Gui97p/wisp/internal/ast"
)

func operatorAt(program *ast.Program, line, col int) (*ast.CallExpr, *protocol.Range) {
	var found *ast.CallExpr
	var rng *protocol.Range
	walkProgram(program, func(expr ast.Expression) {
		var lowered ast.Expression
		var at ast.Point
		var size int
		switch e := expr.(type) {
		case *ast.BinaryExpr:
			lowered, at, size = e.Lowered, e.OpAt, e.OpLen
		case *ast.UnaryExpr:
			lowered, at, size = e.Lowered, e.OpAt, e.OpLen
		case *ast.InExpr:
			lowered, at, size = e.Lowered, e.OpAt, e.OpLen
		default:
			return
		}
		call, ok := lowered.(*ast.CallExpr)
		if !ok || at.Line != line || col < at.Col || col >= at.Col+size {
			return
		}
		found = call
		rng = positionRange(ast.Position{Line: at.Line, Col: at.Col, EndLine: at.Line, EndCol: at.Col + size - 1})
	})
	return found, rng
}

func baseMethodName(name string) string {
	if i := strings.Index(name, "__"); i > 0 {
		return name[:i]
	}
	return name
}

func extensionOperatorHover(sym *analyser.Symbol, local, program *ast.Program) string {
	for _, decl := range local.Declarations {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.ExtensionOf == "" || len(fd.Params) == 0 {
			continue
		}
		if line, _ := fd.Position(); line != sym.Line {
			continue
		}
		text := fmt.Sprintf("func (%s %s) %s(%s)", fd.ExtensionOf, fd.Params[0].Name, fd.MethodOf, paramsText(fd.Params[1:]))
		results := make([]string, len(fd.ReturnTypes))
		for i := range fd.ReturnTypes {
			results[i] = refText(fd.ReturnTypes[i])
		}
		if len(results) == 1 {
			text += " " + results[0]
		} else if len(results) > 1 {
			text += " (" + strings.Join(results, ", ") + ")"
		}
		return renderDoc(text, joinDocs(fd.Doc, "Method."))
	}
	return symbolHover(sym, program)
}
