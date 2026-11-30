package lsp

import (
	"slices"

	"github.com/Gui97p/wisp/internal/ast"
)

func contains(node ast.Node, line, col int) bool {
	sl, sc := node.Position()
	el, ec := node.EndPosition()
	if el == 0 && ec == 0 {
		el, ec = sl, sc
	}

	if line < sl || (line == sl && col < sc) {
		return false
	}
	if line > el || (line == el && col > ec) {
		return false
	}
	return true
}

func paramContains(p *ast.Param, line, col int) bool {
	sl, sc, el, ec := p.Line, p.Col, p.EndLine, p.EndCol
	if sl == 0 && sc == 0 {
		return false
	}
	if el == 0 && ec == 0 {
		el, ec = sl, sc
	}
	if line < sl || (line == sl && col < sc) {
		return false
	}
	if line > el || (line == el && col > ec) {
		return false
	}
	return true
}

func paramAt(program *ast.Program, line, col int) (*ast.Param, ast.Node, int) {
	for _, decl := range program.Declarations {
		if !contains(decl, line, col) {
			continue
		}

		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Receiver != nil && paramContains(d.Receiver, line, col) {
				return d.Receiver, d, -1
			}
			for i := range d.Params {
				if paramContains(&d.Params[i], line, col) {
					return &d.Params[i], d, i
				}
			}
			if d.Body != nil {
				if p, owner, idx := paramInStmt(d.Body, line, col); p != nil {
					return p, owner, idx
				}
			}
		case *ast.ConstDecl:
			for i := range d.Vars {
				if paramContains(&d.Vars[i], line, col) {
					return &d.Vars[i], d, i
				}
			}
		case *ast.VarDecl:
			for i := range d.Vars {
				if paramContains(&d.Vars[i], line, col) {
					return &d.Vars[i], d, i
				}
			}
		}
	}
	return nil, nil, -1
}

func paramInStmt(stmt ast.Statement, line, col int) (*ast.Param, ast.Node, int) {
	if stmt == nil {
		return nil, nil, -1
	}

	switch s := stmt.(type) {
	case *ast.BlockStmt:
		for _, inner := range s.Statements {
			if p, owner, idx := paramInStmt(inner, line, col); p != nil {
				return p, owner, idx
			}
		}
	case *ast.VarStmt:
		for i := range s.Vars {
			if paramContains(&s.Vars[i], line, col) {
				return &s.Vars[i], s, i
			}
		}
	case *ast.ConstStmt:
		for i := range s.Vars {
			if paramContains(&s.Vars[i], line, col) {
				return &s.Vars[i], s, i
			}
		}
	case *ast.IfStmt:
		if p, owner, idx := paramInStmt(s.Then, line, col); p != nil {
			return p, owner, idx
		}
		return paramInStmt(s.Else, line, col)
	case *ast.ForStmt:
		return paramInStmt(s.Body, line, col)
	case *ast.LoopStmt:
		return paramInStmt(s.Body, line, col)
	case *ast.DeferStmt:
		return paramInStmt(s.Body, line, col)
	}
	return nil, nil, -1
}

func exprInProgram(program *ast.Program, line, col int) ast.Expression {
	for _, decl := range program.Declarations {
		if !contains(decl, line, col) {
			continue
		}

		switch d := decl.(type) {
		case *ast.FuncDecl:
			if r := exprInParams(d.Params, line, col); r != nil {
				return r
			}
			for i := range d.ReturnTypes {
				if r := exprInTypeRef(&d.ReturnTypes[i], line, col); r != nil {
					return r
				}
			}
			if d.Body != nil {
				if r := exprInStmt(d.Body, line, col); r != nil {
					return r
				}
			}
		case *ast.StructDecl:
			if r := exprInParams(d.Members, line, col); r != nil {
				return r
			}
		case *ast.StaticAssertDecl:
			if r := exprAt(d.Call, line, col); r != nil {
				return r
			}
		case *ast.ConstDecl:
			if r := exprInParams(d.Vars, line, col); r != nil {
				return r
			}
			if r := firstExpr(line, col, d.Values...); r != nil {
				return r
			}
		case *ast.VarDecl:
			if r := exprInParams(d.Vars, line, col); r != nil {
				return r
			}
			if r := firstExpr(line, col, d.Values...); r != nil {
				return r
			}
		}
	}
	return nil
}

func exprInTypeRef(ref *ast.TypeRef, line, col int) ast.Expression {
	if ref == nil {
		return nil
	}
	for i := range ref.Layers {
		if r := exprAt(ref.Layers[i].Expr, line, col); r != nil {
			return r
		}
	}
	for i := range ref.FuncParams {
		if r := exprInTypeRef(&ref.FuncParams[i], line, col); r != nil {
			return r
		}
	}
	for i := range ref.FuncReturns {
		if r := exprInTypeRef(&ref.FuncReturns[i], line, col); r != nil {
			return r
		}
	}
	return nil
}

func exprInParams(params []ast.Param, line, col int) ast.Expression {
	for i := range params {
		if r := exprInTypeRef(&params[i].Type, line, col); r != nil {
			return r
		}
	}
	return nil
}

func firstExpr(line, col int, exprs ...ast.Expression) ast.Expression {
	for _, e := range exprs {
		if e == nil {
			continue
		}
		if r := exprAt(e, line, col); r != nil {
			return r
		}
	}
	return nil
}

func narrowestExpr(line, col int, exprs ...ast.Expression) ast.Expression {
	var best ast.Expression
	bestSize := 0
	for _, e := range exprs {
		if e == nil {
			continue
		}
		r := exprAt(e, line, col)
		if r == nil {
			continue
		}
		startLine, startCol := r.Position()
		endLine, endCol := r.EndPosition()
		size := (endLine-startLine)*100000 + endCol - startCol
		if best == nil || size < bestSize {
			best, bestSize = r, size
		}
	}
	return best
}

func exprAt(expr ast.Expression, line, col int) ast.Expression {
	if expr == nil || !contains(expr, line, col) {
		return nil
	}

	var child ast.Expression

	switch e := expr.(type) {
	case *ast.BinaryExpr:
		child = firstExpr(line, col, e.Left, e.Right)
	case *ast.UnaryExpr:
		child = exprAt(e.Value, line, col)
	case *ast.DerefExpr:
		child = exprAt(e.Value, line, col)
	case *ast.SpreadExpr:
		child = exprAt(e.Value, line, col)
	case *ast.SpreadPart:
		if e.Index == 0 {
			child = exprAt(e.Value, line, col)
		}
	case *ast.FromEndExpr:
		child = exprAt(e.Value, line, col)
	case *ast.CallExpr:
		child = firstExpr(line, col, e.Name)
		if child == nil {
			child = narrowestExpr(line, col, e.Args...)
		}
	case *ast.MemberExpr:
		child = exprAt(e.Object, line, col)
	case *ast.IndexExpr:
		child = firstExpr(line, col, e.Array, e.Index)
	case *ast.SliceExpr:
		child = firstExpr(line, col, e.Array, e.Start, e.End)
	case *ast.TernaryExpr:
		child = firstExpr(line, col, e.Condition, e.Then, e.Else)
	case *ast.PropagateExpr:
		child = exprAt(e.Value, line, col)
	case *ast.CoalesceExpr:
		child = firstExpr(line, col, e.Left)
		if child == nil {
			child = exprInStmt(e.Block, line, col)
		}
	case *ast.SwitchExpr:
		child = exprInStmtList(e.Prelude, line, col)
		for _, arm := range switchArms(e) {
			if child != nil {
				break
			}
			child = firstExpr(line, col, arm.Condition)
			if child == nil {
				child = firstExpr(line, col, arm.Values...)
			}
			if child == nil {
				child = exprInStmt(arm.Exit, line, col)
			}
		}
	case *ast.BlockExpr:
		child = exprInStmt(e.Block, line, col)
		if child == nil {
			if e.Static && onStaticKeyword(e, line, col) {
				return e
			}
			return nil
		}
	case *ast.TupleExpr:
		child = firstExpr(line, col, e.Elements...)
	case *ast.CastExpr:
		child = exprAt(e.Value, line, col)
	case *ast.ConvExpr:
		child = firstExpr(line, col, e.Args...)
	case *ast.InExpr:
		child = firstExpr(line, col, e.Left, e.Right)
	case *ast.ArrayLiteral:
		child = firstExpr(line, col, e.Elements...)
	case *ast.StructLiteral:
		child = firstExpr(line, col, e.Values...)
	case *ast.AnonLiteral:
		child = firstExpr(line, col, append(slices.Clone(e.Elements), e.Values...)...)
	case *ast.GenericExpr:
		child = exprAt(e.Base, line, col)
	case *ast.FuncLiteral:
		if e.Block != nil {
			child = exprInStmt(e.Block, line, col)
		}
	}

	if child != nil {
		return child
	}
	return expr
}

func exprInStmt(stmt ast.Statement, line, col int) ast.Expression {
	if stmt == nil {
		return nil
	}

	switch s := stmt.(type) {
	case *ast.ExpressionStmt:
		return exprAt(s.Expr, line, col)
	case *ast.BlockStmt:
		return exprInStmtList(s.Statements, line, col)
	case *ast.VarStmt:
		if r := exprInParams(s.Vars, line, col); r != nil {
			return r
		}
		return firstExpr(line, col, s.Values...)
	case *ast.ConstStmt:
		if r := exprInParams(s.Vars, line, col); r != nil {
			return r
		}
		return firstExpr(line, col, s.Values...)
	case *ast.ReturnStmt:
		return firstExpr(line, col, s.Values...)
	case *ast.YieldStmt:
		return firstExpr(line, col, s.Values...)
	case *ast.IfStmt:
		if r := exprAt(s.Condition, line, col); r != nil {
			return r
		}
		if r := exprInStmt(s.Then, line, col); r != nil {
			return r
		}
		return exprInStmt(s.Else, line, col)
	case *ast.ForStmt:
		if r := firstExpr(line, col, s.Range, s.Start, s.End, s.Step); r != nil {
			return r
		}
		return exprInStmt(s.Body, line, col)
	case *ast.LoopStmt:
		if r := firstExpr(line, col, s.Condition, s.UntilCondition); r != nil {
			return r
		}
		return exprInStmt(s.Body, line, col)
	case *ast.DeferStmt:
		return exprInStmt(s.Body, line, col)
	case *ast.AssignStmt:
		return firstExpr(line, col, append(slices.Clone(s.Targets), s.Values...)...)
	case *ast.IncDecStmt:
		return exprAt(s.Target, line, col)
	}

	return nil
}

func exprInStmtList(stmts []ast.Statement, line, col int) ast.Expression {
	for _, s := range stmts {
		if r := exprInStmt(s, line, col); r != nil {
			return r
		}
	}
	return nil
}

func switchArms(expr *ast.SwitchExpr) []*ast.SwitchArm {
	arms := make([]*ast.SwitchArm, 0, len(expr.Arms)+1)
	for i := range expr.Arms {
		arms = append(arms, &expr.Arms[i])
	}
	if expr.Default != nil {
		arms = append(arms, expr.Default)
	}
	return arms
}

func onStaticKeyword(e *ast.BlockExpr, line, col int) bool {
	startLine, startCol := e.Position()
	return line == startLine && col >= startCol && col < startCol+len("static")
}
