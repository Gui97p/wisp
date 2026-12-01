package analyser

import "github.com/Gui97p/wisp/internal/ast"

func (a *Analyser) lowerTernaryCapture(expr *ast.TernaryExpr) {
	src := expr.Condition
	name := expr.Capture
	expr.Capture = ""

	sourceType := a.checkExpr(src)
	if _, bad := sourceType.(InvalidType); bad {
		return
	}
	if !isOptionalType(sourceType) {
		a.errorf(src, "|%s| needs an optional value (?T), got %s", name, sourceType.String()).
			WithHelp("a value that cannot be null is used directly")
		return
	}
	if !isPureOperand(src) {
		a.errorf(src, "an if that gives a value with |%s| needs a variable or a field to test, since the value is read again for %s", name, name)
		return
	}

	if _, isStruct := isOptionalStruct(sourceType); isStruct {
		ident, isIdent := src.(*ast.IdentLiteral)
		if !isIdent {
			a.errorf(src, "an if that gives a value with |%s| needs a variable to test here", name)
			return
		}
		expr.Condition = a.optionalMember(a.copyIdent(ident), optionalPresent)
	} else {
		test := &ast.BinaryExpr{Left: ast.Clone(src, ast.CloneOptions{}), Operator: "!=", Right: &ast.NullLiteral{}}
		a.at(src, test)
		a.at(src, test.Right)
		expr.Condition = test
	}

	var options ast.CloneOptions
	options = ast.CloneOptions{Replace: func(node ast.Node) (ast.Node, bool) {
		id, ok := node.(*ast.IdentLiteral)
		if !ok || id.Value != name {
			return nil, false
		}
		unwrap := &ast.PropagateExpr{Value: ast.Clone(src, ast.CloneOptions{}), Assert: true, Null: true, Unchecked: true}
		a.at(id, unwrap)
		return unwrap, true
	}}
	expr.Then = ast.Clone(expr.Then, options)
}
