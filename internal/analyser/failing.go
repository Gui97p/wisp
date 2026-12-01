package analyser

import (
	"fmt"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
	"github.com/Gui97p/wisp/internal/parser"
)

const externRawPrefix = "__wisp_c_"

func (a *Analyser) expandFailing() {
	changed := false
	out := make([]ast.Declaration, 0, len(a.program.Declarations))
	for _, d := range a.program.Declarations {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || !needsExternWrapper(fd) {
			out = append(out, d)
			continue
		}
		if a.reportFailsProblems(d, fd) {
			out = append(out, d)
			continue
		}
		raw, wrapper := a.splitExtern(fd)
		if wrapper == nil {
			out = append(out, d)
			continue
		}
		if file, known := a.declFiles[d]; known {
			a.declFiles[raw] = file
			a.declFiles[wrapper] = file
		}
		out = append(out, raw, wrapper)
		changed = true
	}
	if changed {
		a.program.Declarations = out
	}
}

func (a *Analyser) reportFailsProblems(d ast.Declaration, fd *ast.FuncDecl) bool {
	if !failingShape(fd) {
		return false
	}
	found := false
	saved := a.currentFile
	a.currentFile = a.declFiles[d]
	for _, tag := range failTags(fd) {
		if message := failsProblem(fd, tag); message != "" {
			a.errorRange(tag.At, "%s", message)
			found = true
		}
	}
	a.currentFile = saved
	return found
}

func hasSliceParam(fd *ast.FuncDecl) bool {
	for _, p := range fd.Params {
		if len(p.Type.Layers) > 0 && p.Type.Layers[0].IsSpan && !p.Type.IsFunc {
			return true
		}
	}
	return false
}

func failTags(fd *ast.FuncDecl) []*ast.Tag {
	return fd.TagsNamed("fails")
}

func failingShape(fd *ast.FuncDecl) bool {
	if !fd.Fallible || len(fd.ReturnTypes) != 1 || fd.ResultName == "" {
		return false
	}
	tags := failTags(fd)
	if len(tags) == 0 {
		return false
	}
	for _, tag := range tags {
		if len(tag.Args) != 2 {
			return false
		}
	}
	return true
}

func isNullCheck(cond ast.Expression, name string) bool {
	binary, ok := cond.(*ast.BinaryExpr)
	if !ok || binary.Operator != "==" {
		return false
	}
	isName := func(e ast.Expression) bool {
		ident, ok := e.(*ast.IdentLiteral)
		return ok && ident.Value == name
	}
	isNull := func(e ast.Expression) bool {
		_, ok := e.(*ast.NullLiteral)
		return ok
	}
	return (isName(binary.Left) && isNull(binary.Right)) || (isNull(binary.Left) && isName(binary.Right))
}

func needsExternWrapper(fd *ast.FuncDecl) bool {
	if !fd.Extern || fd.CVariadic || fd.Receiver != nil || len(fd.TypeParams) > 0 {
		return false
	}
	if failingShape(fd) {
		return true
	}
	return hasSliceParam(fd) && !fd.Fallible && len(failTags(fd)) == 0 && len(fd.ReturnTypes) <= 1
}

func (a *Analyser) splitExtern(fd *ast.FuncDecl) (*ast.FuncDecl, *ast.FuncDecl) {
	tags := failTags(fd)
	fails := failingShape(fd)
	onNull := fails && len(tags) == 1 && isNullCheck(tags[0].Args[0], fd.ResultName)
	resultName := fd.ResultName
	if resultName == "" {
		resultName = "result"
	}

	raw := ast.Clone(fd, ast.CloneOptions{})
	raw.Name = externRawPrefix + fd.Name
	raw.Fallible = false
	raw.Exported = false
	raw.Reach = ast.ReachNone
	raw.Doc = ""
	raw.Tags = nil
	raw.Generated = true
	raw.ResultName = ""
	raw.Params = nil
	pointer := fails && pointerRef(fd.ReturnTypes[0])
	if onNull || pointer {
		raw.ReturnTypes[0].Layers = append([]ast.TypeLayer{{Optional: true}}, raw.ReturnTypes[0].Layers...)
	}

	var params, args []string
	for i, p := range fd.Params {
		name := p.Name
		if name == "" || name == "_" {
			name = fmt.Sprintf("__wisp_arg%d", i)
		}
		params = append(params, p.Type.String()+" "+name)
		if len(p.Type.Layers) > 0 && p.Type.Layers[0].IsSpan && !p.Type.IsFunc {
			element := p.Type
			element.Layers = append([]ast.TypeLayer{}, p.Type.Layers[1:]...)
			pointer := p.Type
			pointer.Layers = append([]ast.TypeLayer{{Pointer: true}}, p.Type.Layers[1:]...)
			raw.Params = append(raw.Params, ast.Param{Name: name, Type: pointer, Line: p.Line, Col: p.Col, EndLine: p.EndLine, EndCol: p.EndCol})
			raw.Params = append(raw.Params, ast.Param{Name: name + "_len", Type: ast.TypeRef{Name: "c_size"}, Line: p.Line, Col: p.Col, EndLine: p.EndLine, EndCol: p.EndCol})
			args = append(args, fmt.Sprintf("(*%s)(%s)", element.String(), name), fmt.Sprintf("c_size(len(%s))", name))
			continue
		}
		next := p
		next.Name = name
		raw.Params = append(raw.Params, next)
		args = append(args, name)
	}
	call := fmt.Sprintf("%s(%s)", raw.Name, strings.Join(args, ", "))

	var source strings.Builder
	returns := ""
	if len(fd.ReturnTypes) == 1 {
		returns = " " + fd.ReturnTypes[0].String()
	}
	switch {
	case fails && onNull:
		fmt.Fprintf(&source, "func %s(%s) !%s {\n%s %s = %s ?? { fail __wisp_failure0; };\nreturn %s;\n}\n", fd.Name, strings.Join(params, ", "), returns[1:], returns[1:], resultName, call, resultName)
	case fails && pointer:
		var checks strings.Builder
		for i := range tags {
			fmt.Fprintf(&checks, "if __wisp_cond%d { fail __wisp_failure%d; }\n", i, i)
		}
		fmt.Fprintf(&source, "func %s(%s) !%s {\n?%s %s = %s;\n%sreturn %s?;\n}\n", fd.Name, strings.Join(params, ", "), returns[1:], returns[1:], resultName, call, checks.String(), resultName)
	case fails:
		var checks strings.Builder
		for i := range tags {
			fmt.Fprintf(&checks, "if __wisp_cond%d { fail __wisp_failure%d; }\n", i, i)
		}
		fmt.Fprintf(&source, "func %s(%s) !%s {\n%s %s = %s;\n%sreturn %s;\n}\n", fd.Name, strings.Join(params, ", "), returns[1:], returns[1:], resultName, call, checks.String(), resultName)
	case returns == "":
		fmt.Fprintf(&source, "func %s(%s) {\n%s;\n}\n", fd.Name, strings.Join(params, ", "), call)
	default:
		fmt.Fprintf(&source, "func %s(%s)%s {\nreturn %s;\n}\n", fd.Name, strings.Join(params, ", "), returns, call)
	}

	program := parser.NewParser(lexer.NewLexer([]byte(source.String()))).ParseProgram()
	if len(program.Declarations) != 1 {
		return nil, nil
	}
	built, ok := program.Declarations[0].(*ast.FuncDecl)
	if !ok {
		return nil, nil
	}

	at := ast.Position{}
	at.Line, at.Col = fd.Position()
	at.EndLine, at.EndCol = fd.EndPosition()
	wrapper := ast.Clone(built, ast.CloneOptions{At: &at, Replace: func(n ast.Node) (ast.Node, bool) {
		ident, isIdent := n.(*ast.IdentLiteral)
		if !isIdent || !fails {
			return nil, false
		}
		for i, tag := range tags {
			switch ident.Value {
			case fmt.Sprintf("__wisp_cond%d", i):
				return ast.Clone(tag.Args[0], ast.CloneOptions{}), true
			case fmt.Sprintf("__wisp_failure%d", i):
				if _, isCall := tag.Args[1].(*ast.CallExpr); isCall {
					return ast.Clone(tag.Args[1], ast.CloneOptions{}), true
				}
				name := &ast.IdentLiteral{Value: "error", Synthetic: true}
				call := &ast.CallExpr{Name: name, Args: []ast.Expression{ast.Clone(tag.Args[1], ast.CloneOptions{})}}
				name.SetPos(at.Line, at.Col)
				name.SetEndPos(at.EndLine, at.EndCol)
				call.SetPos(at.Line, at.Col)
				call.SetEndPos(at.EndLine, at.EndCol)
				return call, true
			}
		}
		return nil, false
	}})
	wrapper.Synthesized = true
	wrapper.Doc = fd.Doc
	wrapper.Exported = fd.Exported
	wrapper.Reach = fd.Reach
	wrapper.Selector, wrapper.SelectorAt = fd.Selector, fd.SelectorAt
	wrapper.NameAt = fd.NameAt
	wrapper.Params = append([]ast.Param{}, wrapper.Params...)
	for i := range wrapper.Params {
		if i < len(fd.Params) {
			wrapper.Params[i].Line, wrapper.Params[i].Col = fd.Params[i].Line, fd.Params[i].Col
			wrapper.Params[i].EndLine, wrapper.Params[i].EndCol = fd.Params[i].EndLine, fd.Params[i].EndCol
		}
	}
	for _, t := range fd.Tags {
		if t.Name != "fails" && t.Name != "symbol" {
			wrapper.Tags = append(wrapper.Tags, t)
		}
	}
	return raw, wrapper
}
