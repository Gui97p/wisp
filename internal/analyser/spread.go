package analyser

import "github.com/Gui97p/wisp/internal/ast"

func (a *Analyser) unwrapSpreads(list []ast.Expression) {
	for _, item := range list {
		if spread, ok := item.(*ast.SpreadExpr); ok {
			a.spreadArgs[spread] = true
		}
	}
}

func hasSpread(a *Analyser, list []ast.Expression) bool {
	for _, item := range list {
		if a.spreadArgs[item] {
			return true
		}
	}
	return false
}

func (a *Analyser) callValues(expr ast.Expression) []Type {
	switch e := expr.(type) {
	case *ast.CallExpr:
		returns := a.checkCallExpr(e)
		if len(returns) == 1 {
			a.info.Types[e] = returns[0]
		}
		return returns
	case *ast.PropagateExpr:
		values := a.checkPropagate(e)
		a.recordValues(e, values)
		return values
	}
	return []Type{a.checkExpr(expr)}
}

func (a *Analyser) spreadValues(expr ast.Expression) []Type {
	inner := expr
	if spread, ok := expr.(*ast.SpreadExpr); ok {
		inner = spread.Value
	}
	values := a.callValues(inner)
	if len(values) == 0 {
		a.error(expr, "... spreads the values of a call, and this call gives none")
		return []Type{InvalidType{}}
	}
	a.info.SpreadTypes[expr] = values
	return values
}

func (a *Analyser) spreadError(node ast.Node) {
	a.error(node, "... spreads the values of a call inside a list of arguments or an array literal").
		WithHelp("in a return, a let or an assignment a call with several values is already spread")
}

func isCallValue(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.CallExpr:
		return true
	case *ast.PropagateExpr:
		_, ok := e.Value.(*ast.CallExpr)
		return ok
	}
	return false
}

func (a *Analyser) flattenSpreads(expr *ast.CallExpr) {
	a.unspread[expr] = append([]ast.Expression{}, expr.Args...)
	var flat []ast.Expression
	for _, arg := range expr.Args {
		if !a.spreadArgs[arg] {
			flat = append(flat, arg)
			continue
		}
		values := a.info.SpreadTypes[arg]
		line, col := arg.Position()
		endLine, endCol := arg.EndPosition()
		for k, value := range values {
			part := &ast.SpreadPart{Value: arg, Index: k, Count: len(values)}
			part.SetPos(line, col)
			part.SetEndPos(endLine, endCol)
			a.info.Types[part] = value
			flat = append(flat, part)
		}
		delete(a.spreadArgs, arg)
	}
	expr.Args = flat
}
