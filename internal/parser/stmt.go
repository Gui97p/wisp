package parser

import (
	"slices"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
)

func (p *Parser) parseStatement() ast.Statement {
	line, col := p.current.Line, p.current.Column

	stmt := p.parseStatementInner()
	if stmt == nil {
		return nil
	}

	stmt.SetPos(line, col)
	stmt.SetEndPos(p.currentEnd())
	return stmt
}

func (p *Parser) parseStatementInner() ast.Statement {
	var stmt ast.Statement

	switch p.current.Type {
	case lexer.TOKEN_CONST:
		stmt = p.parseConstStatement()
	case lexer.TOKEN_LET,
		lexer.TOKEN_INT,
		lexer.TOKEN_INT8,
		lexer.TOKEN_INT16,
		lexer.TOKEN_INT32,
		lexer.TOKEN_INT64,
		lexer.TOKEN_UINT,
		lexer.TOKEN_UINT8,
		lexer.TOKEN_UINT16,
		lexer.TOKEN_UINT32,
		lexer.TOKEN_UINT64,
		lexer.TOKEN_FLOAT,
		lexer.TOKEN_FLOAT32,
		lexer.TOKEN_FLOAT64,
		lexer.TOKEN_STRING,
		lexer.TOKEN_BOOL,
		lexer.TOKEN_BYTE,
		lexer.TOKEN_CHAR:
		stmt = p.parseVarStatement()
	case lexer.TOKEN_IDENT, lexer.TOKEN_STAR, lexer.TOKEN_QUESTION_MARK, lexer.TOKEN_LPAREN, lexer.TOKEN_LBRACKET:
		if p.looksLikeTypeDeclaration() {
			stmt = p.parseVarStatement()
		} else {
			stmt = p.parseSimpleStatement()
		}
	case lexer.TOKEN_LBRACE:
		stmt = p.parseBareBlock()
	case lexer.TOKEN_RETURN, lexer.TOKEN_FAIL:
		stmt = p.parseReturnStatement()
	case lexer.TOKEN_YIELD:
		stmt = p.parseYieldStatement()
	case lexer.TOKEN_MATCH:
		stmt = p.parseSwitchStatement()
	case lexer.TOKEN_EACH:
		stmt = p.parseEachStatement()
	case lexer.TOKEN_STATIC:
		switch p.peek.Type {
		case lexer.TOKEN_IF:
			p.advance()
			stmt = p.parseIfStatement()
			if ifStmt, isIf := stmt.(*ast.IfStmt); isIf {
				ifStmt.Static = true
			}
		case lexer.TOKEN_FOR:
			p.advance()
			forStmt := p.parseForStatement()
			if forStmt == nil {
				return nil
			}
			forStmt.Static = true
			stmt = p.wrapFor(forStmt)
		default:
			stmt = p.parseSimpleStatement()
		}
	case lexer.TOKEN_IF:
		stmt = p.parseIfStatement()
	case lexer.TOKEN_FOR:
		forStmt := p.parseForStatement()
		if forStmt == nil {
			return nil
		}
		stmt = p.wrapFor(forStmt)
	case lexer.TOKEN_LOOP:
		loopStmt := p.parseLoopStatement()
		if loopStmt == nil {
			return nil
		}
		stmt = loopStmt
	case lexer.TOKEN_BREAK:
		stmt = p.parseBreakStatement()
	case lexer.TOKEN_CONTINUE:
		stmt = p.parseContinueStatement()
	case lexer.TOKEN_NATIVE:
		stmt = p.parseNativeStatement()
	case lexer.TOKEN_DEFER:
		stmt = p.parseDeferStatement()
	case lexer.TOKEN_HASH:
		stmt = p.parseLabeledStatement()
	case lexer.TOKEN_COLON:
		stmt = p.rejectColonLabel()
	default:
		stmt = p.parseSimpleStatement()
	}

	if stmt == nil {
		return nil
	}
	return stmt
}

func (p *Parser) parseConstStatement() ast.Statement {
	stmt := &ast.ConstStmt{}

	vars := p.parseConstIdentifiers()
	if vars == nil {
		return nil
	}
	stmt.Vars = vars

	p.advance()

	values := p.parseConstValues()
	if values == nil {
		return nil
	}
	stmt.Values = values

	return stmt
}

func (p *Parser) parseBlockStatement() *ast.BlockStmt {
	block := &ast.BlockStmt{}
	block.SetPos(p.current.Line, p.current.Column)

	for p.peek.Type != lexer.TOKEN_RBRACE && p.peek.Type != lexer.TOKEN_EOF {
		p.advance()

		start := p.checkpoint()
		errorsBefore := len(p.errors)
		stmt := p.parseStatement()

		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		} else if len(p.errors) > errorsBefore {
			p.skipBrokenStatement(start)
		}
	}

	block.SetEndPos(p.peek.Line, p.peek.Column)

	return block
}

func (p *Parser) skipBrokenStatement(start parserCheckpoint) {
	errors := slices.Clone(p.errors)
	p.restore(start)
	p.errors = errors

	startLine := p.current.Line
	depth := 0
	for {
		switch p.current.Type {
		case lexer.TOKEN_LBRACE:
			depth++
		case lexer.TOKEN_RBRACE:
			depth--
		}

		if depth <= 0 {
			if p.current.Type == lexer.TOKEN_SEMICOLON {
				return
			}
			if p.peek.Type == lexer.TOKEN_RBRACE || p.peek.Type == lexer.TOKEN_EOF {
				return
			}
			if p.peek.Line > startLine && startsStatement(p.peek.Type) {
				return
			}
		}
		if p.peek.Type == lexer.TOKEN_EOF {
			return
		}
		p.advance()
	}
}

func startsStatement(t lexer.TokenType) bool {
	if t >= lexer.TOKEN_INT && t <= lexer.TOKEN_STRING {
		return true
	}
	switch t {
	case lexer.TOKEN_LET, lexer.TOKEN_CONST, lexer.TOKEN_IF, lexer.TOKEN_FOR, lexer.TOKEN_LOOP,
		lexer.TOKEN_RETURN, lexer.TOKEN_BREAK, lexer.TOKEN_CONTINUE, lexer.TOKEN_NATIVE,
		lexer.TOKEN_MATCH, lexer.TOKEN_EACH, lexer.TOKEN_DEFER, lexer.TOKEN_YIELD, lexer.TOKEN_FAIL:
		return true
	}
	return false
}

func (p *Parser) parseSimpleStatement() ast.Statement {
	expr := p.parseExpression()
	if expr == nil {
		return nil
	}

	targets := []ast.Expression{expr}
	for p.peek.Type == lexer.TOKEN_COMMA {
		p.advance()
		p.advance()
		next := p.parseExpression()
		if next == nil {
			return nil
		}
		targets = append(targets, next)
	}

	if len(targets) > 1 && p.peek.Type != lexer.TOKEN_ASSIGN {
		p.errorExpected(lexer.TOKEN_ASSIGN, p.peek.Type)
		return nil
	}

	switch p.peek.Type {
	case lexer.TOKEN_ASSIGN,
		lexer.TOKEN_PLUS_ASSIGN,
		lexer.TOKEN_MINUS_ASSIGN,
		lexer.TOKEN_STAR_ASSIGN,
		lexer.TOKEN_SLASH_ASSIGN,
		lexer.TOKEN_PERCENT_ASSIGN,
		lexer.TOKEN_AMP_ASSIGN,
		lexer.TOKEN_PIPE_ASSIGN,
		lexer.TOKEN_XOR_ASSIGN,
		lexer.TOKEN_SHIFT_LEFT_ASSIGN,
		lexer.TOKEN_SHIFT_RIGHT_ASSIGN:
		stmt := p.parseAssignStatement(targets)
		if stmt == nil {
			return nil
		}
		return stmt
	case lexer.TOKEN_INCREMENT, lexer.TOKEN_DECREMENT:
		stmt := p.parseIncDecStatement(expr)
		if stmt == nil {
			return nil
		}
		return stmt
	default:
		stmt := p.finishExpressionStatement(expr)
		if stmt == nil {
			return nil
		}
		return stmt
	}
}

func (p *Parser) finishExpressionStatement(expr ast.Expression) ast.Statement {
	p.endStatement()

	return &ast.ExpressionStmt{Expr: expr}
}

func (p *Parser) parseVarStatement() ast.Statement {
	stmt := &ast.VarStmt{}

	var currentType ast.TypeRef
	if p.current.Type != lexer.TOKEN_LET {
		ref := p.parseTypeDefinitionPrefix()
		if ref == nil {
			return nil
		}
		p.advance()
		currentType = *ref
	} else {
		p.advance()
	}

	return p.parseVarNames(stmt, currentType)
}

func (p *Parser) parseVarNames(stmt *ast.VarStmt, currentType ast.TypeRef) ast.Statement {
	if p.current.Type != lexer.TOKEN_IDENT {
		p.errorExpected(lexer.TOKEN_IDENT, p.current.Type)
		return nil
	}
	name := p.current.Literal
	line, col, endLine, endCol := p.currentIdentPos()

	if !p.checkReservedName(name) {
		return nil
	}

	stmt.Vars = append(stmt.Vars, ast.Param{Name: name, Type: currentType, Line: line, Col: col, EndLine: endLine, EndCol: endCol})

	for p.peek.Type == lexer.TOKEN_COMMA {
		p.advance()
		p.advance()

		if p.current.Type != lexer.TOKEN_IDENT {
			p.errorExpected(lexer.TOKEN_IDENT, p.current.Type)
			return nil
		}
		name := p.current.Literal
		line, col, endLine, endCol := p.currentIdentPos()

		if !p.checkReservedName(name) {
			return nil
		}

		stmt.Vars = append(stmt.Vars, ast.Param{Name: name, Type: currentType, Line: line, Col: col, EndLine: endLine, EndCol: endCol})
	}

	if p.peek.Type == lexer.TOKEN_SEMICOLON {
		if stmt.Vars[0].Type.Name == "" {
			p.error("variable declaration needs a type or a value")
			return nil
		}
		p.advance()
		return stmt
	}

	if !p.expect(lexer.TOKEN_ASSIGN) {
		return nil
	}

	p.advance()

	value := p.parseExpression()
	if value == nil {
		return nil
	}
	stmt.Values = append(stmt.Values, p.implied(value))

	for p.peek.Type == lexer.TOKEN_COMMA {
		p.advance()
		p.advance()
		value := p.parseExpression()
		if value == nil {
			return nil
		}
		stmt.Values = append(stmt.Values, p.implied(value))
	}

	p.endStatement()

	return stmt
}

func (p *Parser) parseAssignStatement(targets []ast.Expression) ast.Statement {
	stmt := &ast.AssignStmt{Targets: targets}

	p.advance()
	stmt.Op = p.current.Literal
	stmt.OpAt = ast.Point{Line: p.current.Line, Col: p.current.Column}
	stmt.OpLen = len(stmt.Op)

	p.advance()

	value := p.parseExpression()
	if value == nil {
		return nil
	}
	stmt.Values = append(stmt.Values, p.implied(value))

	for p.peek.Type == lexer.TOKEN_COMMA {
		p.advance()
		p.advance()
		value := p.parseExpression()
		if value == nil {
			return nil
		}
		stmt.Values = append(stmt.Values, p.implied(value))
	}

	if stmt.Op != "=" && len(stmt.Values) > 1 {
		p.errorf("operator %s accepts a single value", stmt.Op)
		return nil
	}

	p.endStatement()

	return stmt
}

func (p *Parser) parseYieldStatement() ast.Statement {
	line, col := p.current.Line, p.current.Column
	stmt := &ast.YieldStmt{}

	if p.peek.Type == lexer.TOKEN_COLON {
		p.advance()
		p.errorf("a label is written with a #, not a colon: yield #name value;")
		return nil
	}
	if p.peek.Type == lexer.TOKEN_HASH {
		p.advance()
		if !p.expect(lexer.TOKEN_IDENT) {
			return nil
		}
		stmt.Target = p.current.Literal
	}

	if p.peek.Type == lexer.TOKEN_SEMICOLON {
		if stmt.Target != "" && p.kindOfLabel(stmt.Target) == "block" {
			jump := &ast.BreakStmt{Label: stmt.Target, FromYield: true}
			return p.endJump(jump, line, col)
		}
		return p.endJump(stmt, line, col)
	}

	for {
		p.advance()

		expr := p.parseExpression()
		if expr == nil {
			return nil
		}
		stmt.Values = append(stmt.Values, p.implied(expr))

		if p.peek.Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
	}

	return p.endJump(stmt, line, col)
}

func (p *Parser) endJump(stmt ast.Statement, line, col int) ast.Statement {
	if p.peek.Type == lexer.TOKEN_IF {
		p.advance()
		p.errorf("the condition comes first: `return x if c;` is written `if c => return x;`")
		return nil
	}
	p.endStatement()
	return stmt
}

func (p *Parser) parseArrowBody(owner string) (*ast.BlockStmt, bool) {
	hasCapture := p.arrowCapture
	p.advance()
	p.advance()
	line, col := p.current.Line, p.current.Column

	if p.current.Type == lexer.TOKEN_LBRACE {
		block := p.parseBlockStatement()
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil, false
		}
		block.ArrowBraces = true
		return block, true
	}

	previous := p.elseColon
	p.elseColon = owner == "if"
	stmt := p.parseStatement()
	p.elseColon = previous
	if stmt == nil {
		return nil, false
	}
	if _, nested := stmt.(*ast.IfStmt); nested && owner == "if" {
		help := "join the conditions with &&, or use braces"
		if hasCapture {
			help = "the name between pipes only exists in the body, so the second condition cannot be joined with &&: use braces"
		}
		p.errorAt(ast.Position{Line: line, Col: col, EndLine: line, EndCol: col + 1}, "the body of an `if c =>` is not another if").
			WithHelp("%s", help)
		return nil, false
	}

	body := &ast.BlockStmt{Statements: []ast.Statement{stmt}}
	body.SetPos(line, col)
	body.SetEndPos(p.currentEnd())
	return body, true
}

func (p *Parser) skipElse() {
	switch p.peek.Type {
	case lexer.TOKEN_LBRACE:
		p.advance()
		p.parseBlockStatement()
		p.expect(lexer.TOKEN_RBRACE)
	case lexer.TOKEN_IF:
		p.advance()
		p.parseIfStatement()
	case lexer.TOKEN_ARROW:
		p.parseArrowBody("else")
	default:
		p.advance()
		p.parseStatement()
	}
}

func (p *Parser) parseReturnStatement() ast.Statement {
	line, col := p.current.Line, p.current.Column
	stmt := &ast.ReturnStmt{Fail: p.current.Type == lexer.TOKEN_FAIL}

	if stmt.Fail && (p.peek.Type == lexer.TOKEN_SEMICOLON || p.peek.Type == lexer.TOKEN_RBRACE) {
		p.advance()
		p.errorAt(p.currentPosition(), "fail needs the error to leave with: fail error(Kind.NotFound, \"no file\");")
		return nil
	}

	if p.peek.Type == lexer.TOKEN_SEMICOLON {
		p.advance()
		if p.results != nil {
			stmt.Final = true
			stmt.Values = p.resultIdents(p.results, line, col)
			stmt.SetPos(line, col)
			stmt.SetEndPos(p.currentEnd())
		}
		return stmt
	}

	for {
		p.advance()

		expr := p.parseExpression()
		if expr == nil {
			return nil
		}
		stmt.Values = append(stmt.Values, p.implied(expr))

		if p.peek.Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
	}

	if !stmt.Fail {
		p.keepResults(stmt, line, col)
	}
	return p.endJump(stmt, line, col)
}

func (p *Parser) parseSwitchStatement() ast.Statement {
	line, col := p.current.Line, p.current.Column
	p.advance()
	block, value, typed := p.parseSwitchHeader(line, col)
	if block == nil {
		return nil
	}

	if value != nil && !p.expect(lexer.TOKEN_LBRACE) {
		return nil
	}

	first := true
	stmt := &ast.IfStmt{Then: &ast.BlockStmt{}, IsSwitch: true}
	stmt.SetPos(line, col)
	currentIf := stmt

	for p.peek.Type != lexer.TOKEN_RBRACE && p.peek.Type != lexer.TOKEN_EOF && !p.atDefaultArm() {
		if p.oldArmWord() {
			p.rejectOldArm()
			return nil
		}
		if !first {
			newIf := &ast.IfStmt{Then: &ast.BlockStmt{}, SwitchLink: true}
			newIf.SetPos(line, col)
			currentIf.Else = &ast.BlockStmt{Statements: []ast.Statement{newIf}}
			currentIf = newIf
		} else {
			first = false
		}

		armLine, armCol := p.peek.Line, p.peek.Column
		expr, alternatives := p.parseCaseExpression(value, line, col, typed)
		if expr == nil {
			return nil
		}

		currentIf.Condition = expr

		stmts, ok := p.parseSwitchArmBody()
		if !ok {
			return nil
		}
		currentIf.Then.Statements = stmts
		currentIf.Then.SetPos(armLine, armCol)
		currentIf.Then.SetEndPos(p.currentEnd())
		currentIf.SetEndPos(p.currentEnd())

		for _, alternative := range alternatives {
			copied := ast.Clone(currentIf.Then, ast.CloneOptions{})
			link := &ast.IfStmt{Condition: alternative, Then: copied, SwitchLink: true}
			link.SetPos(line, col)
			link.SetEndPos(p.currentEnd())
			currentIf.Else = &ast.BlockStmt{Statements: []ast.Statement{link}}
			currentIf = link
		}
	}

	if first && !p.atDefaultArm() {
		p.errorAt(ast.Position{Line: line, Col: col, EndLine: line, EndCol: col + len("match") - 1}, "a match needs at least one arm: `value => statement;`, or `_ => statement;` for everything")
		p.synchronize()
		return nil
	}

	if p.atDefaultArm() {
		p.advance()
		stmt.SwitchDefault = true
		defaultLine, defaultCol := p.current.Line, p.current.Column

		stmts, ok := p.parseSwitchArmBody()
		if !ok {
			return nil
		}
		currentIf.Else = &ast.BlockStmt{Statements: stmts}
		currentIf.Else.(*ast.BlockStmt).SetPos(defaultLine, defaultCol)
		currentIf.Else.(*ast.BlockStmt).SetEndPos(p.currentEnd())
		currentIf.SetEndPos(p.currentEnd())
		if p.peek.Type != lexer.TOKEN_RBRACE {
			p.errorfNoSync("`_` is the last arm of a match: nothing can come after it")
		}
	}

	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}

	stmt.SetEndPos(p.currentEnd())

	block.Statements = append(block.Statements, stmt)

	return block
}

func (p *Parser) parseSwitchArmBody() ([]ast.Statement, bool) {
	if p.peek.Type == lexer.TOKEN_COLON {
		p.errorf("an arm ends with =>, not with a colon: write value => statement; or value => { ... }")
		return nil, false
	}
	if !p.expect(lexer.TOKEN_ARROW) {
		return nil, false
	}

	if p.peek.Type == lexer.TOKEN_LBRACE {
		p.advance()
		block := p.parseBlockStatement()
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil, false
		}
		return block.Statements, true
	}

	p.advance()
	stmt := p.parseStatement()
	if stmt == nil {
		return nil, false
	}
	return []ast.Statement{stmt}, true
}

func (p *Parser) parseIfStatement() ast.Statement {
	stmt := &ast.IfStmt{}

	p.advance()
	cond, capture, captureAt, ok := p.parseConditionWithCapture()
	if !ok {
		return nil
	}
	stmt.Condition = cond

	if p.peek.Type == lexer.TOKEN_ARROW {
		p.arrowCapture = capture != ""
		body, ok := p.parseArrowBody("if")
		p.arrowCapture = false
		if !ok {
			return nil
		}
		stmt.Then = body
		if p.peek.Type == lexer.TOKEN_COLON {
			p.advance()
			p.advance()
			other := p.parseStatement()
			if other == nil {
				return nil
			}
			if chained, isIf := other.(*ast.IfStmt); isIf {
				stmt.Else = chained
			} else {
				otherBlock := &ast.BlockStmt{Statements: []ast.Statement{other}}
				line, col := p.current.Line, p.current.Column
				otherBlock.SetPos(line, col)
				otherBlock.SetEndPos(p.currentEnd())
				stmt.Else = otherBlock
			}
		}
		if p.peek.Type == lexer.TOKEN_ELSE {
			p.advance()
			p.errorfNoSync("an if written with => writes its else after a colon: if c => a : b; or use braces on both sides")
			p.skipElse()
		}
		if capture != "" {
			return p.wrapCapture(stmt, cond, capture, captureAt)
		}
		return stmt
	}

	if !p.expect(lexer.TOKEN_LBRACE) {
		return nil
	}
	stmt.Then = p.parseBlockStatement()

	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}

	if p.peek.Type == lexer.TOKEN_ELSE {
		p.advance()

		switch p.peek.Type {
		case lexer.TOKEN_LBRACE:
			p.advance()
			stmt.Else = p.parseBlockStatement()
			if !p.expect(lexer.TOKEN_RBRACE) {
				return nil
			}
		case lexer.TOKEN_IF:
			p.advance()
			line, col := p.current.Line, p.current.Column
			stmt.Else = p.parseIfStatement()
			if stmt.Else != nil {
				stmt.Else.SetPos(line, col)
				stmt.Else.SetEndPos(p.currentEnd())
			}
		default:
			p.error("expected statement after else")
			return nil
		}
	}

	if capture != "" {
		return p.wrapCapture(stmt, cond, capture, captureAt)
	}
	return stmt
}

func (p *Parser) parseIncDecStatement(target ast.Expression) ast.Statement {
	stmt := &ast.IncDecStmt{Target: target}

	p.advance()
	stmt.Op = p.current.Literal

	p.endStatement()

	return stmt
}

func (p *Parser) parseForStatement() *ast.ForStmt {
	stmt := &ast.ForStmt{}
	p.advance()

	switch {
	case p.current.Type == lexer.TOKEN_IDENT && p.peek.Type == lexer.TOKEN_COMMA:
		stmt.Var = p.current.Literal
		stmt.VarAt = p.currentPosition()

		if !p.checkReservedName(stmt.Var) {
			return nil
		}

		p.advance()

		if !p.expect(lexer.TOKEN_IDENT) {
			return nil
		}
		stmt.Var2 = p.current.Literal
		stmt.Var2At = p.currentPosition()

		if !p.checkReservedName(stmt.Var2) {
			return nil
		}

		if !p.expect(lexer.TOKEN_IN) {
			return nil
		}
		p.advance()
		prev := p.allowStructLiteral
		p.allowStructLiteral = false
		stmt.Range = p.parseExpression()
		p.allowStructLiteral = prev

	case p.current.Type == lexer.TOKEN_IDENT && p.peek.Type == lexer.TOKEN_IN:
		stmt.Var = p.current.Literal
		stmt.VarAt = p.currentPosition()

		if !p.checkReservedName(stmt.Var) {
			return nil
		}

		p.advance()
		p.advance()

		prev := p.allowStructLiteral
		p.allowStructLiteral = false
		expr := p.parseExpressionPratt(RANGE)
		p.allowStructLiteral = prev

		if p.peek.Type == lexer.TOKEN_RANGE || p.peek.Type == lexer.TOKEN_RANGE_OPEN {
			open := p.peek.Type == lexer.TOKEN_RANGE_OPEN
			stmt.Start = expr
			p.advance()
			p.advance()
			prev := p.allowStructLiteral
			p.allowStructLiteral = false
			stmt.End = p.parseExpressionPratt(RANGE)
			p.allowStructLiteral = prev
			if open && stmt.End != nil {
				p.makeExclusive(stmt, nil, false)
			}
		} else if p.lowerRangeChain(stmt, expr) {
		} else {
			stmt.Range = expr
		}

	default:
		prev := p.allowStructLiteral
		p.allowStructLiteral = false
		stmt.End = p.parseExpression()
		p.allowStructLiteral = prev
	}

	if p.peek.Type == lexer.TOKEN_ARROW {
		body, ok := p.parseArrowBody("for")
		if !ok {
			return nil
		}
		stmt.Body = body
		return stmt
	}

	if !p.expect(lexer.TOKEN_LBRACE) {
		return nil
	}
	stmt.Body = p.parseBlockStatement()

	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}

	return stmt
}

func (p *Parser) parseLoopStatement() *ast.LoopStmt {
	stmt := &ast.LoopStmt{}

	var capture string
	var captureAt ast.Position
	var source ast.Expression
	if p.peek.Type != lexer.TOKEN_LBRACE && p.peek.Type != lexer.TOKEN_ARROW {
		p.advance()
		cond, name, at, ok := p.parseConditionWithCapture()
		if !ok {
			return nil
		}
		if name != "" {
			capture, captureAt, source = name, at, cond
		} else {
			stmt.Condition = cond
		}
	}

	arrow := p.peek.Type == lexer.TOKEN_ARROW
	if arrow {
		body, ok := p.parseArrowBody("loop")
		if !ok {
			return nil
		}
		stmt.Body = body
	} else {
		if !p.expect(lexer.TOKEN_LBRACE) {
			return nil
		}
		stmt.Body = p.parseBlockStatement()

		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
	}

	if capture != "" {
		line, col := source.Position()
		leave := &ast.BreakStmt{}
		leave.SetPos(line, col)
		leave.SetEndPos(p.currentEnd())
		otherwise := &ast.BlockStmt{Statements: []ast.Statement{leave}}
		otherwise.SetPos(line, col)
		otherwise.SetEndPos(p.currentEnd())
		test := &ast.IfStmt{Then: stmt.Body, Else: otherwise}
		test.SetPos(line, col)
		test.SetEndPos(p.currentEnd())
		wrapped := p.wrapCapture(test, source, capture, captureAt)
		stmt.Body = &ast.BlockStmt{Statements: []ast.Statement{wrapped}}
		stmt.Body.SetPos(line, col)
		stmt.Body.SetEndPos(p.currentEnd())
	}

	if p.peek.Type == lexer.TOKEN_UNTIL {
		p.advance()
		if arrow {
			p.errorfNoSync("an until goes after braces: write loop { ... } until c;")
		}
		if stmt.Condition != nil || capture != "" {
			p.error("a loop takes either a condition or an until, not both")
			return nil
		}
		p.advance()
		prev := p.allowStructLiteral
		p.allowStructLiteral = false
		stmt.UntilCondition = p.parseExpression()
		p.allowStructLiteral = prev
		if stmt.UntilCondition == nil {
			return nil
		}

		p.endStatement()
	}

	return stmt
}

func (p *Parser) parseJumpLabel(keyword string) (string, bool) {
	switch p.peek.Type {
	case lexer.TOKEN_COLON:
		if p.elseColon {
			return "", true
		}
		p.advance()
		p.errorf("a label is written with a #, not a colon: %s #name", keyword)
		return "", false
	case lexer.TOKEN_HASH:
		p.advance()
		if !p.expect(lexer.TOKEN_IDENT) {
			return "", false
		}
		return p.current.Literal, true
	case lexer.TOKEN_IDENT:
		p.advance()
		p.errorAt(p.currentPosition(), "a label is written with a #, as in %s #%s", keyword, p.current.Literal)
		return "", false
	}
	return "", true
}

func (p *Parser) parseBreakStatement() ast.Statement {
	line, col := p.current.Line, p.current.Column
	stmt := &ast.BreakStmt{}

	label, ok := p.parseJumpLabel("break")
	if !ok {
		return nil
	}
	stmt.Label = label
	if label != "" && p.peek.Type != lexer.TOKEN_SEMICOLON {
		p.advance()
		p.errorf("break does not carry a value: write yield #%s value;", label)
		return nil
	}

	return p.endJump(stmt, line, col)
}

func (p *Parser) parseContinueStatement() ast.Statement {
	line, col := p.current.Line, p.current.Column
	stmt := &ast.ContinueStmt{}

	label, ok := p.parseJumpLabel("continue")
	if !ok {
		return nil
	}
	stmt.Label = label

	return p.endJump(stmt, line, col)
}

func (p *Parser) parseDeferStatement() ast.Statement {
	stmt := &ast.DeferStmt{}

	if p.peek.Type == lexer.TOKEN_NOT {
		p.advance()
		stmt.OnError = true

		if p.peek.Type == lexer.TOKEN_PIPE {
			p.advance()
			if !p.expect(lexer.TOKEN_IDENT) {
				return nil
			}
			stmt.ErrorBind = p.current.Literal
			stmt.ErrorBindAt = p.currentPosition()
			if !p.checkReservedName(stmt.ErrorBind) {
				return nil
			}
			if !p.expect(lexer.TOKEN_PIPE) {
				return nil
			}
		}
	}

	if p.peek.Type == lexer.TOKEN_LBRACE {
		p.advance()
		block := p.parseBlockStatement()
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
		stmt.Body = block
		if p.peek.Type == lexer.TOKEN_SEMICOLON {
			p.advance()
		}
		return stmt
	}

	p.advance()
	body := p.parseStatement()
	if body == nil {
		return nil
	}
	stmt.Body = body
	return stmt
}

func (p *Parser) parseNativeStatement() ast.Statement {
	stmt := &ast.NativeStmt{}

	if p.peek.Type == lexer.TOKEN_IDENT {
		p.errorf("write the architecture in angle brackets: native<%s>", p.peek.Literal)
		return nil
	}
	if p.peek.Type == lexer.TOKEN_LT {
		selector, at, ok := p.parseSelector()
		if !ok {
			p.synchronize()
			return nil
		}
		stmt.Backend, stmt.BackendAt = selector, at
	}

	if p.peek.Type != lexer.TOKEN_LBRACE {
		p.advance()
		p.errorAt(p.currentPosition(), "a native statement is a block: native<arch> { mov rax, x; }")
		return nil
	}
	stmt.BodyAt = p.peekPosition()
	instrs, ok := p.parseNativeBlock()
	if !ok {
		return nil
	}
	stmt.Instrs = instrs
	return stmt
}

func (p *Parser) parseLabeledStatement() ast.Statement {
	if !p.expect(lexer.TOKEN_IDENT) {
		return nil
	}

	label := p.current.Literal

	if !p.checkReservedName(label) {
		return nil
	}

	p.advance()

	switch p.current.Type {
	case lexer.TOKEN_FOR:
		p.labelKinds = append(p.labelKinds, labelKind{label, "loop"})
		stmt := p.parseForStatement()
		p.labelKinds = p.labelKinds[:len(p.labelKinds)-1]
		if stmt == nil {
			return nil
		}
		stmt.Label = label
		return p.wrapFor(stmt)
	case lexer.TOKEN_LOOP:
		p.labelKinds = append(p.labelKinds, labelKind{label, "loop"})
		stmt := p.parseLoopStatement()
		p.labelKinds = p.labelKinds[:len(p.labelKinds)-1]
		if stmt == nil {
			return nil
		}
		stmt.Label = label
		return stmt
	case lexer.TOKEN_LBRACE:
		p.labelKinds = append(p.labelKinds, labelKind{label, "block"})
		block := p.parseBlockStatement()
		p.labelKinds = p.labelKinds[:len(p.labelKinds)-1]
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
		block.Label = label
		return block
	default:
		p.error("expected for, loop or a block after label")
		return nil
	}
}

func (p *Parser) parseBareBlock() ast.Statement {
	block := p.parseBlockStatement()
	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}
	return block
}

func (p *Parser) rejectColonLabel() ast.Statement {
	p.errorf("a label is written with a #, not a colon: #name for ... { }")
	return nil
}

func (p *Parser) keepResults(stmt *ast.ReturnStmt, line, col int) {
	for i, value := range stmt.Values {
		blank, ok := value.(*ast.IdentLiteral)
		if !ok || blank.Value != "_" {
			continue
		}
		if p.results == nil {
			bl, bc := blank.Position()
			p.errorAt(ast.Position{Line: bl, Col: bc, EndLine: bl, EndCol: bc}, "`_` in a return keeps the value of a named result, and this function has none")
			continue
		}
		if i < len(p.results) {
			kept := p.resultIdents(p.results, line, col)[i]
			kept.SetPos(blank.Position())
			kept.SetEndPos(blank.EndPosition())
			stmt.Values[i] = kept
		}
	}
}
