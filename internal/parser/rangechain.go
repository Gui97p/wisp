package parser

import (
	"github.com/Gui97p/wisp/internal/ast"
)

const stepMustBePositive = "the step of a range must be positive: use rev(...) to count down"

type rangeSpec struct {
	start, end    ast.Expression
	open          bool
	before, after ast.Expression
	reversed      bool
}

func builtinRangeCall(expr ast.Expression, name string, args int) *ast.CallExpr {
	call, ok := expr.(*ast.CallExpr)
	if !ok || call.Range {
		return nil
	}
	id, ok := call.Name.(*ast.IdentLiteral)
	if !ok || id.Value != name || len(call.Args) != args {
		return nil
	}
	return call
}

func chainSpec(expr ast.Expression) (*rangeSpec, bool) {
	if call, ok := expr.(*ast.CallExpr); ok && call.Range {
		return &rangeSpec{start: call.Args[0], end: call.Args[1], open: call.RangeOpen}, true
	}
	if call := builtinRangeCall(expr, "step", 2); call != nil {
		spec, ok := chainSpec(call.Args[0])
		if !ok {
			return nil, false
		}
		if spec.reversed {
			spec.after = call.Args[1]
		} else {
			spec.before = call.Args[1]
		}
		return spec, true
	}
	if call := builtinRangeCall(expr, "rev", 1); call != nil {
		spec, ok := chainSpec(call.Args[0])
		if !ok || spec.reversed {
			return nil, false
		}
		spec.reversed = true
		return spec, true
	}
	return nil, false
}

func (p *Parser) stepOperand(guard *forGuard, step ast.Expression) ast.Expression {
	if value, ok := literalInt(step); ok {
		if value <= 0 {
			line, col := step.Position()
			endLine, endCol := step.EndPosition()
			p.errorAt(ast.Position{Line: line, Col: col, EndLine: endLine, EndCol: endCol}, "%s", stepMustBePositive)
		}
		return step
	}
	operand := p.bindOperand(guard, step)
	clone := func() ast.Expression { return ast.Clone(operand, ast.CloneOptions{}) }
	zero := p.numberAt(0, step)
	test := &ast.BinaryExpr{Left: clone(), Operator: "<=", Right: zero, Synthetic: true}
	p.place(step, test)
	panicName := &ast.IdentLiteral{Value: "panic", Synthetic: true}
	p.place(step, panicName)
	message := &ast.StringLiteral{Value: stepMustBePositive}
	p.place(step, message)
	call := &ast.CallExpr{Name: panicName, Args: []ast.Expression{message}}
	p.place(step, call)
	exit := &ast.ExpressionStmt{Expr: call}
	p.place(step, exit)
	then := &ast.BlockStmt{Statements: []ast.Statement{exit}}
	p.place(step, then)
	check := &ast.IfStmt{Condition: test, Then: then}
	p.place(step, check)
	guard.checks = append(guard.checks, check)
	return operand
}

func (p *Parser) place(at ast.Node, node ast.Node) {
	line, col := at.Position()
	node.SetPos(line, col)
	endLine, endCol := at.EndPosition()
	node.SetEndPos(endLine, endCol)
}

func (p *Parser) lowerRangeChain(stmt *ast.ForStmt, expr ast.Expression) bool {
	spec, ok := chainSpec(expr)
	if !ok {
		return false
	}
	guard := p.guardOf(stmt)

	if !spec.reversed {
		stmt.Start, stmt.End = spec.start, spec.end
		if spec.before != nil {
			stmt.Step = p.stepOperand(guard, spec.before)
		}
		if spec.open {
			p.makeExclusive(stmt, expr, spec.before != nil)
		}
		return true
	}

	one := p.numberAt(1, spec.end)
	before := spec.before
	if before == nil {
		before = one
	}
	loopStep := spec.after
	if loopStep == nil {
		loopStep = before
	}
	before = p.stepOperand(guard, before)
	if spec.after != nil {
		loopStep = p.stepOperand(guard, loopStep)
	} else {
		loopStep = before
	}

	copyOf := func(e ast.Expression) ast.Expression { return ast.Clone(e, ast.CloneOptions{}) }

	lo, loOK := literalInt(spec.start)
	hi, hiOK := literalInt(spec.end)
	by, byOK := literalInt(before)
	if loOK && hiOK && byOK {
		upper := hi
		if spec.open {
			upper = hi - 1
		}
		if upper < lo {
			stmt.Start, stmt.End = p.numberAt(0, spec.start), p.numberAt(1, spec.end)
			stmt.Step = p.numberAt(-1, spec.end)
			delete(p.guards, stmt)
			return true
		}
		last := lo + (upper-lo)/by*by
		stmt.Start, stmt.End = p.numberAt(last, spec.end), p.numberAt(lo, spec.start)
		stmt.Step = p.negated(loopStep)
		delete(p.guards, stmt)
		return true
	}

	start := p.bindOperand(guard, spec.start)
	end := p.bindOperand(guard, spec.end)

	var upper ast.Expression = copyOf(end)
	if spec.open {
		upper = &ast.BinaryExpr{Left: upper, Operator: "-", Right: p.numberAt(1, spec.end), Synthetic: true}
		p.place(spec.end, upper)
	}
	last := upper
	if value, lit := literalInt(before); !lit || value != 1 {
		span := &ast.BinaryExpr{Left: upper, Operator: "-", Right: copyOf(start), Synthetic: true}
		p.place(spec.end, span)
		whole := &ast.BinaryExpr{Left: span, Operator: "/", Right: copyOf(before), Synthetic: true}
		p.place(spec.end, whole)
		scaled := &ast.BinaryExpr{Left: whole, Operator: "*", Right: copyOf(before), Synthetic: true}
		p.place(spec.end, scaled)
		last = &ast.BinaryExpr{Left: copyOf(start), Operator: "+", Right: scaled, Synthetic: true}
		p.place(spec.end, last)
	}

	cmp := "<="
	if spec.open {
		cmp = "<"
	}
	cond := &ast.BinaryExpr{Left: copyOf(start), Operator: cmp, Right: copyOf(end), Synthetic: true}
	p.place(spec.end, cond)
	guard.cond = cond

	stmt.Start, stmt.End = last, copyOf(start)
	stmt.Step = p.negated(loopStep)
	return true
}

func (p *Parser) negated(step ast.Expression) ast.Expression {
	if value, ok := literalInt(step); ok {
		return p.numberAt(-value, step)
	}
	neg := &ast.UnaryExpr{Operator: "-", Value: ast.Clone(step, ast.CloneOptions{})}
	p.place(step, neg)
	return neg
}
