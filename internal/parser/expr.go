package parser

import (
	"math"
	"strconv"
	"unicode/utf8"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
)

func (p *Parser) parseExpression() ast.Expression {
	return p.parseExpressionPratt(LOWEST)
}

func (p *Parser) parseExpressionPratt(precedence Precedence) ast.Expression {
	left := p.parsePrefix()
	if left == nil {
		return nil
	}

	compared := false
	for p.peek.Type != lexer.TOKEN_EOF && (precedence < p.peekPrecedence() || (p.peek.Type == lexer.TOKEN_LT && isNameExpr(left))) {
		if p.captureAllowed && p.peek.Type == lexer.TOKEN_PIPE && p.atCapture() {
			break
		}
		line, col := left.Position()

		comparing := isComparisonToken(p.peek.Type)
		if comparing && compared {
			p.advance()
			p.errorf("a comparison cannot be chained: write `a == b && b == c`, or `x in low..high` to test a range")
			return nil
		}

		if p.peek.Type == lexer.TOKEN_LT && isNameExpr(left) {
			if generic := p.tryGenericRef(left); generic != nil {
				if g, isGeneric := generic.(*ast.GenericExpr); isGeneric {
					g.SetPos(line, col)
					g.SetEndPos(p.currentEnd())
				} else {
					id := generic.(*ast.IdentLiteral)
					id.SetEndPos(p.currentEnd())
				}
				left = generic
				continue
			}
			if precedence >= p.peekPrecedence() {
				break
			}
		}

		switch p.peek.Type {
		case lexer.TOKEN_LPAREN:
			p.advance()
			left = p.parseCallExpression(left)
		case lexer.TOKEN_LBRACKET:
			p.advance()
			left = p.parseIndexSliceExpression(left)
		case lexer.TOKEN_LBRACE:
			if !p.allowStructLiteral {
				return left
			}
			p.advance()
			left = p.parseStructLiteral(left)
		default:
			p.advance()
			left = p.parseInfix(left)
		}

		if left == nil {
			return nil
		}
		compared = comparing
		left.SetPos(line, col)
		left.SetEndPos(p.currentEnd())
	}

	left.SetEndPos(p.currentEnd())
	return left
}

func (p *Parser) parsePrefix() ast.Expression {
	line, col := p.current.Line, p.current.Column

	expr := p.parsePrefixInner()
	if expr == nil {
		return nil
	}
	expr.SetPos(line, col)
	expr.SetEndPos(p.currentEnd())
	return expr
}

func (p *Parser) parsePrefixInner() ast.Expression {
	switch p.current.Type {
	case lexer.TOKEN_IF:
		return p.parseIfExpression()
	case lexer.TOKEN_MATCH:
		return p.parseSwitchExpression()
	case lexer.TOKEN_EACH:
		p.errorf("each runs statements and gives no value: use match here, or write each on its own line")
		return nil
	case lexer.TOKEN_INT_LITERAL:
		u, err := p.parseUintLiteral(p.current.Literal)
		if err != nil {
			p.errorf("integer literal %s exceeds 64 bits", p.current.Literal)
			return nil
		}
		return &ast.IntLiteral{Value: int64(u), Unsigned: u > math.MaxInt64}
	case lexer.TOKEN_STRING_LITERAL:
		literal := &ast.StringLiteral{Value: p.current.Literal}
		if len(p.current.Map) > 0 {
			literal.Map = make([]ast.Point, len(p.current.Map))
			for i, at := range p.current.Map {
				literal.Map[i] = ast.Point{Line: at.Line, Col: at.Col}
			}
		}
		if p.current.CString {
			conv := &ast.ConvExpr{Args: []ast.Expression{literal}, Type: ast.TypeRef{Name: "c_char", Layers: []ast.TypeLayer{{Pointer: true}}, Line: p.current.Line, Col: p.current.Column, EndLine: p.current.EndLine, EndCol: p.current.EndColumn}}
			literal.SetPos(p.current.Line, p.current.Column)
			return conv
		}
		return literal
	case lexer.TOKEN_CHAR_LITERAL:
		value, _ := utf8.DecodeRuneInString(p.current.Literal)
		return &ast.CharLiteral{Value: value}
	case lexer.TOKEN_FLOAT_LITERAL:
		f, err := strconv.ParseFloat(p.current.Literal, 64)
		if err != nil {
			p.error("float literal out of range")
			return nil
		}
		return &ast.FloatLiteral{Value: f}
	case lexer.TOKEN_TRUE, lexer.TOKEN_FALSE:
		return &ast.BoolLiteral{Value: p.current.Type == lexer.TOKEN_TRUE}
	case lexer.TOKEN_STATIC:
		if !p.expect(lexer.TOKEN_LBRACE) {
			return nil
		}
		block := p.parseBlockStatement()
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
		return &ast.BlockExpr{Block: block, Static: true}
	case lexer.TOKEN_IDENT:
		return &ast.IdentLiteral{Value: p.current.Literal}
	case lexer.TOKEN_INT, lexer.TOKEN_UINT,
		lexer.TOKEN_INT8, lexer.TOKEN_UINT8,
		lexer.TOKEN_INT16, lexer.TOKEN_UINT16,
		lexer.TOKEN_INT32, lexer.TOKEN_UINT32,
		lexer.TOKEN_INT64, lexer.TOKEN_UINT64,
		lexer.TOKEN_FLOAT, lexer.TOKEN_FLOAT32, lexer.TOKEN_FLOAT64,
		lexer.TOKEN_BOOL, lexer.TOKEN_BYTE, lexer.TOKEN_CHAR, lexer.TOKEN_STRING:
		if p.peek.Type == lexer.TOKEN_LPAREN || p.peek.Type == lexer.TOKEN_RPAREN || p.peek.Type == lexer.TOKEN_COMMA {
			return &ast.IdentLiteral{Value: p.typeWord()}
		}
	case lexer.TOKEN_NULL:
		return &ast.NullLiteral{}
	case lexer.TOKEN_DOT:
		if p.peek.Type == lexer.TOKEN_LBRACE {
			p.advance()
			return p.parseAnonLiteral()
		}
		if !p.expect(lexer.TOKEN_IDENT) {
			return nil
		}
		return &ast.DotIdent{Name: p.current.Literal}
	case lexer.TOKEN_LBRACKET:
		return p.parseArrayLiteral()
	case lexer.TOKEN_LBRACE:
		block := p.parseBlockStatement()
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
		return &ast.BlockExpr{Block: block}
	case lexer.TOKEN_COLON:
		p.errorf("a label is written with a #, not a colon: #name { ... }")
		return nil
	case lexer.TOKEN_HASH:
		if !p.expect(lexer.TOKEN_IDENT) {
			return nil
		}
		label := p.current.Literal
		if !p.checkReservedName(label) || !p.expect(lexer.TOKEN_LBRACE) {
			return nil
		}
		p.labelKinds = append(p.labelKinds, labelKind{label, "value"})
		block := p.parseBlockStatement()
		p.labelKinds = p.labelKinds[:len(p.labelKinds)-1]
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
		return &ast.BlockExpr{Block: block, Label: label}

	case lexer.TOKEN_MINUS,
		lexer.TOKEN_NOT,
		lexer.TOKEN_AMP,
		lexer.TOKEN_NXOR:
		return p.parseUnaryExpression()

	case lexer.TOKEN_STAR:
		p.error("`*` does not dereference: write `p@` to read through a pointer, or `(*T)(x)` to convert to a pointer")
		return nil

	case lexer.TOKEN_LPAREN:
		if p.looksLikePointerConversion() {
			return p.parsePointerConversion()
		}
		if p.looksLikeLambda() {
			return p.parseFuncLiteral()
		}
		if p.peek.Type == lexer.TOKEN_STAR || p.peek.Type == lexer.TOKEN_QUESTION_MARK {
			return p.parsePointerConversion()
		}
		return p.parseGroupedExpression()
	}

	p.error("expected expression")
	return nil
}

func (p *Parser) looksLikePointerConversion() bool {
	cp := p.checkpoint()
	defer p.restore(cp)

	p.advance()
	if p.current.Type != lexer.TOKEN_STAR && p.current.Type != lexer.TOKEN_QUESTION_MARK {
		return false
	}

	ref := p.parseTypeDefinitionPrefix()
	if ref == nil || ref.IsFunc || ref.Name == "" {
		return false
	}
	if !p.expect(lexer.TOKEN_RPAREN) {
		return false
	}

	return p.peek.Type == lexer.TOKEN_LPAREN
}

func (p *Parser) parsePointerConversion() ast.Expression {
	p.advance()

	ref := p.parseTypeDefinitionPrefix()
	if ref == nil {
		return nil
	}

	if !p.expect(lexer.TOKEN_RPAREN) || !p.expect(lexer.TOKEN_LPAREN) {
		return nil
	}

	args := p.parseCallArgs()
	p.spread = false
	if args == nil {
		return nil
	}

	return &ast.ConvExpr{Type: *ref, Args: args}
}

func (p *Parser) parseFuncLiteral() ast.Expression {
	outer, outerResults := p.labelKinds, p.results
	p.labelKinds, p.results = nil, nil
	defer func() { p.labelKinds, p.results = outer, outerResults }()
	lit := &ast.FuncLiteral{}
	lit.Params = p.parseFuncParamList()
	if p.cVariadic {
		p.cVariadic = false
		p.error("a variadic without a name is only for extern functions")
		return nil
	}

	if !p.expect(lexer.TOKEN_RPAREN) {
		return nil
	}

	if p.peek.Type != lexer.TOKEN_ARROW {
		p.advance()
		types, fallible, ok := p.parseReturnSpec(true, false)
		if !ok {
			return nil
		}
		lit.ReturnTypes = types
		lit.Fallible = fallible
	}

	if !p.expect(lexer.TOKEN_ARROW) {
		return nil
	}

	if p.peek.Type == lexer.TOKEN_LBRACE {
		p.advance()
		lit.Block = p.parseBlockStatement()
		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
	} else {
		line, col := p.current.Line, p.current.Column

		want := max(1, len(lit.ReturnTypes))
		stmt := &ast.ReturnStmt{}
		for {
			p.advance()

			expr := p.parseExpression()
			if expr == nil {
				return nil
			}
			stmt.Values = append(stmt.Values, p.implied(expr))

			if len(stmt.Values) >= want || p.peek.Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
		}
		stmt.SetPos(line, col)
		stmt.SetEndPos(p.currentEnd())
		lit.Block = &ast.BlockStmt{Statements: []ast.Statement{stmt}}
		lit.Block.SetPos(line, col)
		lit.Block.SetEndPos(p.currentEnd())
	}

	return lit
}

func (p *Parser) parseUnaryExpression() ast.Expression {
	op := p.current.Literal
	at := ast.Point{Line: p.current.Line, Col: p.current.Column}

	p.advance()

	right := p.parseExpressionPratt(PREFIX)
	if right == nil {
		return nil
	}

	return &ast.UnaryExpr{
		Operator: op,
		Value:    right,
		OpAt:     at,
		OpLen:    len(op),
	}
}

func (p *Parser) parseInfix(left ast.Expression) ast.Expression {
	switch p.current.Type {
	case lexer.TOKEN_PLUS,
		lexer.TOKEN_MINUS,
		lexer.TOKEN_STAR,
		lexer.TOKEN_SLASH,
		lexer.TOKEN_PERCENT,
		lexer.TOKEN_EQUAL,
		lexer.TOKEN_NOT_EQUAL,
		lexer.TOKEN_LT,
		lexer.TOKEN_LTE,
		lexer.TOKEN_GT,
		lexer.TOKEN_GTE,
		lexer.TOKEN_AND,
		lexer.TOKEN_OR,
		lexer.TOKEN_XOR,
		lexer.TOKEN_SHIFT_LEFT,
		lexer.TOKEN_SHIFT_RIGHT,
		lexer.TOKEN_AMP,
		lexer.TOKEN_PIPE:
		return p.parseBinaryExpression(left)
	case lexer.TOKEN_DOT:
		return p.parseMemberExpression(left)
	case lexer.TOKEN_QUESTION_MARK:
		switch p.peek.Type {
		case lexer.TOKEN_IDENT, lexer.TOKEN_INT_LITERAL, lexer.TOKEN_FLOAT_LITERAL, lexer.TOKEN_STRING_LITERAL,
			lexer.TOKEN_CHAR_LITERAL, lexer.TOKEN_TRUE, lexer.TOKEN_FALSE, lexer.TOKEN_NULL:
			p.errorf("there is no `c ? a : b`: write `if c => a : b`")
			return nil
		}
		return &ast.PropagateExpr{Value: left, Assert: true, Null: true}
	case lexer.TOKEN_COALESCE:
		return p.parseCoalesceExpr(left)
	case lexer.TOKEN_NOT:
		expr := &ast.PropagateExpr{Value: left}
		if p.peek.Type == lexer.TOKEN_NOT {
			p.advance()
			expr.Assert = true
		}
		return expr
	case lexer.TOKEN_DOT_QUESTION:
		p.errorf("the assert is written `x?` now, without the dot: `x.?` is `x?`")
		return nil
	case lexer.TOKEN_AT:
		return &ast.DerefExpr{Value: left}
	case lexer.TOKEN_IN:
		return p.parseInExpr(left)
	case lexer.TOKEN_NOT_IN:
		line, col := left.Position()
		inner := p.parseInExpr(left)
		if inner == nil {
			return nil
		}
		negated := &ast.UnaryExpr{Operator: "!", Value: inner}
		negated.SetPos(line, col)
		negated.SetEndPos(p.currentEnd())
		return negated
	case lexer.TOKEN_RANGE, lexer.TOKEN_RANGE_OPEN:
		return p.parseRangeExpr(left)
	}

	return left
}

func (p *Parser) parseBinaryExpression(left ast.Expression) ast.Expression {
	op := p.current.Literal
	precedece := p.currentPrecedence()
	at := ast.Point{Line: p.current.Line, Col: p.current.Column}

	p.advance()

	right := p.parseExpressionPratt(precedece)
	if right == nil {
		return nil
	}

	return &ast.BinaryExpr{
		Left:     left,
		Operator: op,
		Right:    right,
		OpAt:     at,
		OpLen:    len(op),
	}
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.advance()

	line, col := p.current.Line, p.current.Column

	prev := p.allowStructLiteral
	p.allowStructLiteral = true
	expr := p.parseExpression()
	if expr != nil && p.peek.Type == lexer.TOKEN_COMMA {
		tuple := &ast.TupleExpr{Elements: []ast.Expression{expr}}
		tuple.SetPos(line, col)
		for p.peek.Type == lexer.TOKEN_COMMA {
			p.advance()
			p.advance()
			element := p.parseExpression()
			if element == nil {
				p.allowStructLiteral = prev
				return nil
			}
			tuple.Elements = append(tuple.Elements, element)
		}
		expr = tuple
	}
	p.allowStructLiteral = prev

	if !p.expect(lexer.TOKEN_RPAREN) {
		p.errorExpected(lexer.TOKEN_RPAREN, p.current.Type)
		return nil
	}

	if tuple, ok := expr.(*ast.TupleExpr); ok {
		tuple.SetEndPos(p.currentEnd())
	}

	return expr
}

func (p *Parser) parseMemberExpression(object ast.Expression) ast.Expression {
	if p.peek.Type == lexer.TOKEN_LPAREN {
		p.advance()
		p.advance()
		inner := p.parseExpression()
		if inner == nil || !p.expect(lexer.TOKEN_RPAREN) {
			return nil
		}
		return &ast.MemberExpr{Object: object, Splice: inner, FieldAt: p.currentPosition()}
	}
	if !p.expect(lexer.TOKEN_IDENT) {
		return nil
	}

	return &ast.MemberExpr{Object: object, Field: p.current.Literal, FieldAt: p.currentPosition()}
}

func (p *Parser) parseCallExpression(name ast.Expression) ast.Expression {
	savedOperands := p.typeOperands
	if id, ok := name.(*ast.IdentLiteral); ok {
		switch id.Value {
		case "sizeof", "alignof", "offsetof", "typeName", "memberCount":
			p.typeOperands = true
		}
	}
	args := p.parseCallArgs()
	p.typeOperands = savedOperands
	if args == nil {
		return nil
	}

	call := &ast.CallExpr{Name: name, Args: args, Spread: p.spread}
	p.spread = false
	return call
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

func (p *Parser) implied(expr ast.Expression) ast.Expression {
	if p.peek.Type == lexer.TOKEN_VARIADIC && isCallValue(expr) {
		p.advance()
	}
	return expr
}

func (p *Parser) spreadIfCall(expr ast.Expression) ast.Expression {
	if p.peek.Type != lexer.TOKEN_VARIADIC || !isCallValue(expr) {
		return expr
	}
	line, col := expr.Position()
	p.advance()
	spread := &ast.SpreadExpr{Value: expr}
	spread.SetPos(line, col)
	spread.SetEndPos(p.currentEnd())
	return spread
}

func (p *Parser) parseCallArgs() []ast.Expression {
	args := []ast.Expression{}

	if p.peek.Type == lexer.TOKEN_RPAREN {
		p.advance()
		return args
	}

	p.advance()
	prev := p.allowStructLiteral
	p.allowStructLiteral = true
	arg := p.parseExpression()
	p.allowStructLiteral = prev
	if arg == nil {
		return nil
	}
	args = append(args, p.spreadIfCall(arg))

	for p.peek.Type == lexer.TOKEN_COMMA {
		p.advance()
		p.advance()
		prev := p.allowStructLiteral
		p.allowStructLiteral = true
		arg := p.parseExpression()
		p.allowStructLiteral = prev
		if arg == nil {
			return nil
		}
		args = append(args, p.spreadIfCall(arg))
	}

	if p.peek.Type == lexer.TOKEN_VARIADIC {
		p.advance()
		p.spread = true
	}

	if p.peek.Type != lexer.TOKEN_RPAREN {
		p.errorfNoSync("expected '%s' got '%s'", lexer.TOKEN_RPAREN.DisplayName(), p.peek.Type.DisplayName())
		return args
	}
	p.advance()

	return args
}

func isRangeToken(t lexer.TokenType) bool {
	return t == lexer.TOKEN_RANGE || t == lexer.TOKEN_RANGE_OPEN
}

func (p *Parser) parseSliceBound() ast.Expression {
	prev := p.allowStructLiteral
	p.allowStructLiteral = true
	defer func() { p.allowStructLiteral = prev }()
	if p.current.Type == lexer.TOKEN_XOR {
		return p.parseFromEnd()
	}
	return p.parseExpressionPratt(RANGE)
}

func (p *Parser) parseFromEnd() ast.Expression {
	line, col := p.current.Line, p.current.Column
	p.advance()
	value := p.parseExpressionPratt(PREFIX)
	if value == nil {
		return nil
	}
	node := &ast.FromEndExpr{Value: value}
	node.SetPos(line, col)
	endLine, endCol := value.EndPosition()
	node.SetEndPos(endLine, endCol)
	return node
}

func (p *Parser) parseIndexSliceExpression(array ast.Expression) ast.Expression {
	p.advance()

	var start ast.Expression
	if !isRangeToken(p.current.Type) {
		start = p.parseSliceBound()
		if start == nil {
			return nil
		}
		if !isRangeToken(p.peek.Type) {
			if !p.expect(lexer.TOKEN_RBRACKET) {
				return nil
			}
			return &ast.IndexExpr{Array: array, Index: start}
		}
		p.advance()
	}

	inclusive := p.current.Type == lexer.TOKEN_RANGE
	slice := &ast.SliceExpr{Array: array, Start: start}
	if p.peek.Type != lexer.TOKEN_RBRACKET {
		p.advance()
		slice.End = p.parseSliceBound()
		if slice.End == nil {
			return nil
		}
		if inclusive {
			slice.End = p.afterLast(slice.End)
		}
	} else if inclusive {
		p.error("a slice with ..= needs an end: write a..=b, or a.. to go to the end")
		return nil
	}
	if !p.expect(lexer.TOKEN_RBRACKET) {
		return nil
	}
	return slice
}

func (p *Parser) afterLast(end ast.Expression) ast.Expression {
	if fromEnd, ok := end.(*ast.FromEndExpr); ok {
		fromEnd.Value = p.beforeLast(fromEnd.Value)
		return fromEnd
	}
	if value, ok := literalInt(end); ok {
		return p.numberAt(value+1, end)
	}
	next := &ast.BinaryExpr{Left: end, Operator: "+", Right: p.numberAt(1, end), Synthetic: true}
	line, col := end.Position()
	endLine, endCol := end.EndPosition()
	next.SetPos(line, col)
	next.SetEndPos(endLine, endCol)
	return next
}

func (p *Parser) beforeLast(count ast.Expression) ast.Expression {
	if value, ok := literalInt(count); ok && value >= 1 {
		return p.numberAt(value-1, count)
	}
	prior := &ast.BinaryExpr{Left: count, Operator: "-", Right: p.numberAt(1, count), Synthetic: true}
	line, col := count.Position()
	endLine, endCol := count.EndPosition()
	prior.SetPos(line, col)
	prior.SetEndPos(endLine, endCol)
	return prior
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	ref := p.parseTypeDefinitionPrefix()
	if ref == nil {
		return nil
	}
	if len(ref.Layers) == 0 || (!ref.Layers[0].IsSpan && ref.Layers[0].Pointer) {
		p.error("a literal that starts with [ needs an array or slice type, such as [3]int{1, 2, 3}")
		return nil
	}
	if p.peek.Type == lexer.TOKEN_LPAREN && len(ref.Layers) == 1 && ref.Layers[0].IsSpan {
		p.advance()
		args := p.parseCallArgs()
		p.spread = false
		if args == nil {
			return nil
		}
		return &ast.ConvExpr{Type: *ref, Args: args}
	}
	if p.peek.Type != lexer.TOKEN_LBRACE {
		p.errorf("expected { after the type %s: write %s{...}", ref.String(), ref.String())
		return nil
	}
	p.advance()

	arr := &ast.ArrayLiteral{Type: ref}
	if p.peek.Type == lexer.TOKEN_RBRACE {
		p.advance()
		return arr
	}
	elements, count, ok := p.parseLiteralElements()
	if !ok {
		return nil
	}
	arr.Elements = elements
	arr.Fill = count != nil
	arr.Count = count
	return arr
}

func (p *Parser) parseFillCount() (ast.Expression, bool) {
	p.advance()
	if p.peek.Type == lexer.TOKEN_IDENT && p.peek.Literal == "_" {
		p.advance()
		id := &ast.IdentLiteral{Value: "_"}
		id.SetPos(p.current.Line, p.current.Column)
		id.SetEndPos(p.currentEnd())
		return id, true
	}
	p.advance()
	count := p.parseExpression()
	return count, count != nil
}

func (p *Parser) rejectFillDots() {
	p.advance()
	p.errorfNoSync("... spreads the values of a call: to fill an array write {value; count}, or {value; _} for the size of the type")
}

func (p *Parser) parseLiteralElements() ([]ast.Expression, ast.Expression, bool) {
	var elements []ast.Expression
	for {
		p.advance()
		prev := p.allowStructLiteral
		p.allowStructLiteral = true
		el := p.parseExpression()
		p.allowStructLiteral = prev
		if el == nil {
			return nil, nil, false
		}
		if p.peek.Type == lexer.TOKEN_VARIADIC {
			if !isCallValue(el) {
				p.rejectFillDots()
				return nil, nil, false
			}
			el = p.spreadIfCall(el)
		}
		elements = append(elements, el)
		if p.peek.Type == lexer.TOKEN_SEMICOLON {
			if len(elements) > 1 {
				p.error("a fill is {value; count} with nothing else in the braces")
				return nil, nil, false
			}
			count, ok := p.parseFillCount()
			if !ok || !p.expect(lexer.TOKEN_RBRACE) {
				return nil, nil, false
			}
			return elements, count, true
		}
		if p.peek.Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
		if p.peek.Type == lexer.TOKEN_RBRACE {
			break
		}
	}
	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil, nil, false
	}
	return elements, nil, true
}

func (p *Parser) parseAnonLiteral() ast.Expression {
	lit := &ast.AnonLiteral{}
	if p.peek.Type == lexer.TOKEN_RBRACE {
		p.advance()
		return lit
	}

	for {
		p.advance()
		prev := p.allowStructLiteral
		p.allowStructLiteral = true
		first := p.parseExpression()
		p.allowStructLiteral = prev
		if first == nil {
			return nil
		}

		if p.peek.Type == lexer.TOKEN_VARIADIC {
			if !isCallValue(first) {
				p.rejectFillDots()
				return nil
			}
			first = p.spreadIfCall(first)
		}

		if p.peek.Type == lexer.TOKEN_SEMICOLON {
			if len(lit.Elements) > 0 || len(lit.Keys) > 0 {
				p.error("a fill is {value; count} with nothing else in the braces")
				return nil
			}
			count, ok := p.parseFillCount()
			if !ok || !p.expect(lexer.TOKEN_RBRACE) {
				return nil
			}
			lit.Elements = []ast.Expression{first}
			lit.Fill = true
			lit.Count = count
			return lit
		}

		key, isKey := first.(*ast.IdentLiteral)
		if isKey && p.peek.Type == lexer.TOKEN_COLON {
			if !onlyNames(lit.Elements) {
				p.error("a literal is either values or name: value pairs; only a bare name can sit beside the pairs, as shorthand for name: name")
				return nil
			}
			line, col := key.Position()
			p.advance()
			p.advance()
			value := p.parseExpression()
			if value == nil {
				return nil
			}
			lit.Keys = append(lit.Keys, key.Value)
			lit.KeyAt = append(lit.KeyAt, ast.Position{Line: line, Col: col, EndLine: line, EndCol: col + len(key.Value) - 1})
			lit.Values = append(lit.Values, value)
		} else {
			if _, bare := first.(*ast.IdentLiteral); len(lit.Keys) > 0 && !bare {
				p.error("a literal is either values or name: value pairs; only a bare name can sit beside the pairs, as shorthand for name: name")
				return nil
			}
			lit.Elements = append(lit.Elements, first)
		}

		if p.peek.Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
		if p.peek.Type == lexer.TOKEN_RBRACE {
			break
		}
	}
	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}
	return lit
}

func onlyNames(elements []ast.Expression) bool {
	for _, element := range elements {
		if _, bare := element.(*ast.IdentLiteral); !bare {
			return false
		}
	}
	return true
}

func (p *Parser) parseStructLiteral(left ast.Expression) ast.Expression {
	var lit *ast.StructLiteral
	switch l := left.(type) {
	case *ast.IdentLiteral:
		lit = &ast.StructLiteral{Name: l.Value}
	case *ast.GenericExpr:
		switch base := l.Base.(type) {
		case *ast.IdentLiteral:
			lit = &ast.StructLiteral{Name: base.Value, TypeArgs: l.Args}
		case *ast.MemberExpr:
			module, ok := base.Object.(*ast.IdentLiteral)
			if !ok {
				p.error("expected identifier before {")
				return nil
			}
			lit = &ast.StructLiteral{Module: module.Value, Name: base.Field, TypeArgs: l.Args}
		default:
			p.error("expected a type name before {")
			return nil
		}
	case *ast.DotIdent:
		lit = &ast.StructLiteral{Name: l.Name, Dot: true}
	case *ast.MemberExpr:
		if generic, isGeneric := l.Object.(*ast.GenericExpr); isGeneric {
			switch base := generic.Base.(type) {
			case *ast.IdentLiteral:
				lit = &ast.StructLiteral{Name: base.Value, TypeArgs: generic.Args, Variant: l.Field}
			case *ast.MemberExpr:
				module, ok := base.Object.(*ast.IdentLiteral)
				if !ok {
					p.error("expected identifier before {")
					return nil
				}
				lit = &ast.StructLiteral{Module: module.Value, Name: base.Field, TypeArgs: generic.Args, Variant: l.Field}
			default:
				p.error("expected a type name before {")
				return nil
			}
			break
		}
		if inner, nested := l.Object.(*ast.MemberExpr); nested {
			module, ok := inner.Object.(*ast.IdentLiteral)
			if !ok {
				p.error("expected identifier before {")
				return nil
			}
			lit = &ast.StructLiteral{Module: module.Value, Name: inner.Field, Variant: l.Field}
			break
		}
		module, ok := l.Object.(*ast.IdentLiteral)
		if !ok {
			p.error("expected identifier before {")
			return nil
		}
		lit = &ast.StructLiteral{Module: module.Value, Name: l.Field}
	default:
		p.error("expected identifier before {")
		return nil
	}

	if p.peek.Type == lexer.TOKEN_RBRACE {
		p.advance()
		return lit
	}

	for {
		if !p.expect(lexer.TOKEN_IDENT) {
			return nil
		}
		key := p.current.Literal
		keyAt := p.currentPosition()
		var value ast.Expression
		if p.peek.Type == lexer.TOKEN_COMMA || p.peek.Type == lexer.TOKEN_RBRACE {
			name := &ast.IdentLiteral{Value: key}
			name.SetPos(keyAt.Line, keyAt.Col)
			name.SetEndPos(keyAt.EndLine, keyAt.EndCol)
			value = name
		} else {
			if !p.expect(lexer.TOKEN_COLON) {
				return nil
			}
			p.advance()
			value = p.parseExpression()
			if value == nil {
				return nil
			}
		}
		lit.Keys = append(lit.Keys, key)
		lit.KeyAt = append(lit.KeyAt, keyAt)
		lit.Values = append(lit.Values, value)

		if p.peek.Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
		if p.peek.Type == lexer.TOKEN_RBRACE {
			break
		}
	}

	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}
	return lit
}

func (p *Parser) parseIfExpression() ast.Expression {
	p.advance()
	cond, capture, captureAt, ok := p.parseConditionWithCapture()
	if !ok {
		return nil
	}
	if p.peek.Type != lexer.TOKEN_ARROW {
		p.errorf("an if that gives a value is written if condition => a : b")
		return nil
	}
	p.advance()
	p.advance()
	then := p.parseExpression()
	if then == nil {
		return nil
	}
	if p.peek.Type != lexer.TOKEN_COLON {
		p.errorf("an if that gives a value needs its else after a colon: if condition => a : b")
		return nil
	}
	p.advance()
	p.advance()
	other := p.parseExpressionPratt(TERNARY)
	if other == nil {
		return nil
	}
	ternary := &ast.TernaryExpr{Condition: cond, Then: then, Else: other, Capture: capture, CaptureAt: captureAt}
	if capture == "" || pureSource(cond) {
		return ternary
	}

	decl, ident := p.captureSource(cond)
	ternary.Condition = ident
	line, col := cond.Position()
	endLine, endCol := other.EndPosition()
	give := &ast.YieldStmt{Values: []ast.Expression{ternary}}
	give.SetPos(line, col)
	give.SetEndPos(endLine, endCol)
	body := &ast.BlockStmt{Statements: []ast.Statement{decl, give}}
	body.SetPos(line, col)
	body.SetEndPos(endLine, endCol)
	block := &ast.BlockExpr{Block: body}
	block.SetPos(line, col)
	block.SetEndPos(endLine, endCol)
	return block
}

func pureSource(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.IdentLiteral:
		return true
	case *ast.MemberExpr:
		return pureSource(e.Object)
	}
	return false
}

func (p *Parser) parseCoalesceExpr(left ast.Expression) ast.Expression {
	line, col := p.current.Line, p.current.Column
	p.advance()

	expr := &ast.CoalesceExpr{Left: left}
	expr.SetPos(line, col)

	if p.current.Type == lexer.TOKEN_LBRACE {
		expr.Block = p.parseBlockStatement()

		if !p.expect(lexer.TOKEN_RBRACE) {
			return nil
		}
		return expr
	}

	switch p.current.Type {
	case lexer.TOKEN_RETURN, lexer.TOKEN_FAIL:
		return p.parseReturnHandler(expr)
	case lexer.TOKEN_BREAK, lexer.TOKEN_CONTINUE:
		return p.parseJumpHandler(expr)
	}

	if p.current.Type == lexer.TOKEN_PIPE {
		if !p.expect(lexer.TOKEN_IDENT) {
			return nil
		}
		expr.ErrorBind = p.current.Literal
		expr.ErrorBindAt = p.currentPosition()

		if !p.checkReservedName(expr.ErrorBind) {
			return nil
		}

		if !p.expect(lexer.TOKEN_PIPE) {
			return nil
		}

		switch p.peek.Type {
		case lexer.TOKEN_LBRACE:
			p.advance()
			expr.Block = p.parseBlockStatement()

			if !p.expect(lexer.TOKEN_RBRACE) {
				return nil
			}
			return expr
		case lexer.TOKEN_RETURN, lexer.TOKEN_FAIL:
			p.advance()
			return p.parseReturnHandler(expr)
		case lexer.TOKEN_BREAK, lexer.TOKEN_CONTINUE:
			p.advance()
			return p.parseJumpHandler(expr)
		}

		p.advance()
	}

	value := p.parseExpression()
	if value == nil {
		return nil
	}

	if isPanicCall(value) {
		stmt := &ast.ExpressionStmt{Expr: value}
		line, col := value.Position()
		endLine, endCol := value.EndPosition()
		stmt.SetPos(line, col)
		stmt.SetEndPos(endLine, endCol)
		expr.Block = &ast.BlockStmt{Statements: []ast.Statement{stmt}}
		expr.Block.(*ast.BlockStmt).SetPos(line, col)
		expr.Block.(*ast.BlockStmt).SetEndPos(endLine, endCol)
		return expr
	}

	expr.Block = valueHandler(value)
	return expr
}

func isPanicCall(value ast.Expression) bool {
	call, ok := value.(*ast.CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Name.(*ast.IdentLiteral)
	return ok && id.Value == "panic"
}

func valueHandler(value ast.Expression) *ast.BlockStmt {
	values := []ast.Expression{value}
	if tuple, ok := value.(*ast.TupleExpr); ok {
		values = tuple.Elements
	}

	line, col := value.Position()
	endLine, endCol := value.EndPosition()

	yield := &ast.YieldStmt{Values: values, Implicit: true}
	yield.SetPos(line, col)
	yield.SetEndPos(endLine, endCol)

	block := &ast.BlockStmt{Statements: []ast.Statement{yield}}
	block.SetPos(line, col)
	block.SetEndPos(endLine, endCol)
	return block
}

func (p *Parser) parseJumpHandler(expr *ast.CoalesceExpr) ast.Expression {
	line, col := p.current.Line, p.current.Column
	isBreak := p.current.Type == lexer.TOKEN_BREAK

	keyword := "continue"
	if isBreak {
		keyword = "break"
	}
	label, ok := p.parseJumpLabel(keyword)
	if !ok {
		return nil
	}

	var stmt ast.Statement
	if isBreak {
		jump := &ast.BreakStmt{Label: label}
		jump.SetPos(line, col)
		jump.SetEndPos(p.currentEnd())
		stmt = jump
	} else {
		jump := &ast.ContinueStmt{Label: label}
		jump.SetPos(line, col)
		jump.SetEndPos(p.currentEnd())
		stmt = jump
	}
	expr.Block = handlerBlock(stmt)
	return expr
}

func handlerBlock(stmt ast.Statement) *ast.BlockStmt {
	block := &ast.BlockStmt{Statements: []ast.Statement{stmt}}
	line, col := stmt.Position()
	endLine, endCol := stmt.EndPosition()
	block.SetPos(line, col)
	block.SetEndPos(endLine, endCol)
	return block
}

func (p *Parser) parseReturnHandler(expr *ast.CoalesceExpr) ast.Expression {
	retLine, retCol := p.current.Line, p.current.Column

	ret := &ast.ReturnStmt{Fail: p.current.Type == lexer.TOKEN_FAIL}
	if p.peek.Type == lexer.TOKEN_SEMICOLON || p.peek.Type == lexer.TOKEN_RBRACE || p.peek.Type == lexer.TOKEN_RPAREN || p.peek.Type == lexer.TOKEN_COMMA {
		p.bareResults(ret, retLine, retCol)
		ret.SetPos(retLine, retCol)
		ret.SetEndPos(p.currentEnd())
		expr.Block = handlerBlock(ret)
		return expr
	}
	for {
		p.advance()
		value := p.parseExpression()
		if value == nil {
			return nil
		}
		ret.Values = append(ret.Values, p.implied(value))

		if p.peek.Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
	}
	if !ret.Fail {
		p.keepResults(ret, retLine, retCol)
	}
	ret.SetPos(retLine, retCol)
	ret.SetEndPos(p.currentEnd())
	expr.Block = handlerBlock(ret)
	return expr
}

func (p *Parser) parseInExpr(left ast.Expression) ast.Expression {
	line, col := left.Position()
	opAt := ast.Point{Line: p.current.Line, Col: p.current.Column}
	opLen := len(p.current.Literal)
	p.advance()

	operand, held := left, (*ast.VarStmt)(nil)
	if !pureSource(left) {
		var ident *ast.IdentLiteral
		held, ident = p.holdSource(left, "__wisp_in_")
		operand = ident
	}

	if p.current.Type == lexer.TOKEN_LPAREN {
		if list := p.parseInList(operand, line, col); list != nil {
			return p.releaseOperand(held, list, line, col)
		}
	}

	start := p.parseExpressionPratt(COMPARISON)
	if start == nil {
		return nil
	}

	if p.peek.Type == lexer.TOKEN_RANGE || p.peek.Type == lexer.TOKEN_RANGE_OPEN {
		upperOperator := "<="
		if p.peek.Type == lexer.TOKEN_RANGE_OPEN {
			upperOperator = "<"
		}
		p.advance()
		p.advance()
		end := p.parseExpressionPratt(COMPARISON)
		if end == nil {
			return nil
		}

		lower := &ast.BinaryExpr{Left: operand, Operator: ">=", Right: start}
		lower.SetPos(line, col)
		lower.SetEndPos(start.EndPosition())
		upper := &ast.BinaryExpr{Left: operand, Operator: upperOperator, Right: end}
		upper.SetPos(line, col)
		upper.SetEndPos(p.currentEnd())

		result := &ast.BinaryExpr{Left: lower, Operator: "&&", Right: upper}
		result.SetPos(line, col)
		result.SetEndPos(p.currentEnd())

		return p.releaseOperand(held, result, line, col)
	}

	expr := &ast.InExpr{Left: left, Right: start, OpAt: opAt, OpLen: opLen}
	expr.SetPos(line, col)
	return expr
}

func (p *Parser) parseSwitchExpression() ast.Expression {
	line, col := p.current.Line, p.current.Column
	p.advance()
	block, value, typed := p.parseSwitchHeader(line, col)
	if block == nil {
		return nil
	}

	if value != nil && !p.expect(lexer.TOKEN_LBRACE) {
		return nil
	}

	expr := &ast.SwitchExpr{Prelude: block.Statements, Subjectless: value == nil}

	for p.peek.Type != lexer.TOKEN_RBRACE && p.peek.Type != lexer.TOKEN_EOF && !p.atDefaultArm() {
		if p.oldArmWord() {
			p.rejectOldArm()
			return nil
		}
		armLine, armCol := p.peek.Line, p.peek.Column
		condition, alternatives := p.parseCaseExpression(value, line, col, typed)
		if condition == nil {
			return nil
		}

		if !p.expect(lexer.TOKEN_ARROW) {
			return nil
		}

		arm, ok := p.parseSwitchArm()
		if !ok {
			return nil
		}
		arm.Condition = condition
		arm.SetPos(armLine, armCol)
		expr.Arms = append(expr.Arms, arm)
		for _, alternative := range alternatives {
			expr.Arms = append(expr.Arms, cloneArm(arm, alternative))
		}
	}

	if p.atDefaultArm() {
		armLine, armCol := p.peek.Line, p.peek.Column
		p.advance()

		if !p.expect(lexer.TOKEN_ARROW) {
			return nil
		}

		arm, ok := p.parseSwitchArm()
		if !ok {
			return nil
		}
		arm.SetPos(armLine, armCol)
		expr.Default = &arm
		if p.peek.Type != lexer.TOKEN_RBRACE {
			p.errorfNoSync("`_` is the last arm of a match: nothing can come after it")
		}
	}

	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}

	return expr
}

func (p *Parser) parseSwitchArm() (ast.SwitchArm, bool) {
	var arm ast.SwitchArm
	p.advance()

	switch p.current.Type {
	case lexer.TOKEN_RETURN, lexer.TOKEN_FAIL:
		stmt := p.parseReturnArm()
		if stmt == nil {
			return arm, false
		}
		arm.Exit = stmt
	case lexer.TOKEN_BREAK, lexer.TOKEN_CONTINUE:
		arm.Exit = p.parseJumpArm()
	default:
		for {
			value := p.parseExpression()
			if value == nil {
				return arm, false
			}
			arm.Values = append(arm.Values, value)

			if p.peek.Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
			p.advance()
		}
	}

	if len(arm.Values) == 1 {
		if inner, isMatch := arm.Values[0].(*ast.SwitchExpr); isMatch && exitsEverywhere(inner) {
			stop := &ast.ExpressionStmt{Expr: inner}
			line, col := inner.Position()
			endLine, endCol := inner.EndPosition()
			stop.SetPos(line, col)
			stop.SetEndPos(endLine, endCol)
			arm.Exit = stop
			arm.Values = nil
		}
	}

	if len(arm.Values) == 1 {
		if block, isBlock := arm.Values[0].(*ast.BlockExpr); isBlock && leavesWithoutValue(block) {
			arm.Exit = block.Block
			arm.Values = nil
		}
	}

	arm.SetEndPos(p.currentEnd())
	if arm.Exit != nil && p.peek.Type != lexer.TOKEN_SEMICOLON {
		return arm, true
	}
	if len(arm.Values) == 1 && p.peek.Type != lexer.TOKEN_SEMICOLON {
		if _, isBlock := arm.Values[0].(*ast.BlockExpr); isBlock {
			return arm, true
		}
	}
	p.endStatement()
	return arm, true
}

func (p *Parser) parseReturnArm() ast.Statement {
	line, col := p.current.Line, p.current.Column
	ret := &ast.ReturnStmt{Fail: p.current.Type == lexer.TOKEN_FAIL}

	if p.peek.Type != lexer.TOKEN_SEMICOLON {
		for {
			p.advance()
			value := p.parseExpression()
			if value == nil {
				return nil
			}
			ret.Values = append(ret.Values, p.implied(value))

			if p.peek.Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
		}
		if !ret.Fail {
			p.keepResults(ret, line, col)
		}
	} else {
		p.bareResults(ret, line, col)
	}

	ret.SetPos(line, col)
	ret.SetEndPos(p.currentEnd())
	return ret
}

func (p *Parser) parseJumpArm() ast.Statement {
	line, col := p.current.Line, p.current.Column
	isBreak := p.current.Type == lexer.TOKEN_BREAK

	keyword := "continue"
	if isBreak {
		keyword = "break"
	}
	label, ok := p.parseJumpLabel(keyword)
	if !ok {
		return nil
	}

	var stmt ast.Statement
	if isBreak {
		jump := &ast.BreakStmt{Label: label}
		jump.SetPos(line, col)
		jump.SetEndPos(p.currentEnd())
		stmt = jump
	} else {
		jump := &ast.ContinueStmt{Label: label}
		jump.SetPos(line, col)
		jump.SetEndPos(p.currentEnd())
		stmt = jump
	}
	return stmt
}

func (p *Parser) parseRangeExpr(start ast.Expression) ast.Expression {
	line, col := p.current.Line, p.current.Column
	open := p.current.Type == lexer.TOKEN_RANGE_OPEN
	p.advance()
	end := p.parseExpressionPratt(RANGE)
	if end == nil {
		return nil
	}
	callee := "__wisp_range"
	if open {
		callee = "__wisp_range_open"
	}
	name := &ast.IdentLiteral{Value: callee, Synthetic: true}
	name.SetPos(line, col)
	name.SetEndPos(line, col+1)
	call := &ast.CallExpr{Name: name, Args: []ast.Expression{start, end}, Range: true, RangeOpen: open}
	call.SetPos(line, col)
	call.SetEndPos(p.currentEnd())
	return call
}

func cloneArm(arm ast.SwitchArm, condition ast.Expression) ast.SwitchArm {
	copied := ast.SwitchArm{Condition: condition, NodePos: arm.NodePos}
	for _, v := range arm.Values {
		copied.Values = append(copied.Values, ast.Clone(v, ast.CloneOptions{}))
	}
	if arm.Exit != nil {
		copied.Exit = ast.Clone(arm.Exit, ast.CloneOptions{})
	}
	return copied
}

func exitsEverywhere(expr *ast.SwitchExpr) bool {
	if expr.Default == nil || expr.Default.Exit == nil {
		return false
	}
	for i := range expr.Arms {
		if expr.Arms[i].Exit == nil {
			return false
		}
	}
	return true
}

func leavesWithoutValue(block *ast.BlockExpr) bool {
	if block.Label != "" || block.Static || block.Block == nil || len(block.Block.Statements) == 0 {
		return false
	}
	switch block.Block.Statements[len(block.Block.Statements)-1].(type) {
	case *ast.ReturnStmt, *ast.BreakStmt, *ast.ContinueStmt:
	default:
		return false
	}
	yields := false
	ast.Inspect(block.Block, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.BlockExpr, *ast.FuncLiteral:
			return false
		case *ast.YieldStmt:
			yields = true
		}
		return !yields
	})
	return !yields
}

func (p *Parser) parseInList(left ast.Expression, line, col int) ast.Expression {
	cp := p.checkpoint()
	p.advance()
	first := p.parseExpression()
	if first == nil || p.peek.Type != lexer.TOKEN_COMMA {
		p.restore(cp)
		return nil
	}

	var result ast.Expression
	item := first
	for {
		same := &ast.BinaryExpr{Left: left, Operator: "==", Right: item}
		same.SetPos(line, col)
		same.SetEndPos(p.currentEnd())
		if result == nil {
			result = same
		} else {
			either := &ast.BinaryExpr{Left: result, Operator: "||", Right: same}
			either.SetPos(line, col)
			either.SetEndPos(p.currentEnd())
			result = either
		}
		if p.peek.Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
		if p.peek.Type == lexer.TOKEN_RPAREN {
			break
		}
		p.advance()
		item = p.parseExpression()
		if item == nil {
			return nil
		}
	}
	if !p.expect(lexer.TOKEN_RPAREN) {
		return nil
	}
	return result
}

func (p *Parser) releaseOperand(held *ast.VarStmt, result ast.Expression, line, col int) ast.Expression {
	if held == nil {
		return result
	}
	endLine, endCol := p.currentEnd()
	give := &ast.YieldStmt{Values: []ast.Expression{result}}
	give.SetPos(line, col)
	give.SetEndPos(endLine, endCol)
	body := &ast.BlockStmt{Statements: []ast.Statement{held, give}}
	body.SetPos(line, col)
	body.SetEndPos(endLine, endCol)
	block := &ast.BlockExpr{Block: body}
	block.SetPos(line, col)
	block.SetEndPos(endLine, endCol)
	return block
}

func isComparisonToken(t lexer.TokenType) bool {
	switch t {
	case lexer.TOKEN_EQUAL, lexer.TOKEN_NOT_EQUAL, lexer.TOKEN_LT, lexer.TOKEN_LTE, lexer.TOKEN_GT, lexer.TOKEN_GTE:
		return true
	}
	return false
}

func (p *Parser) bareResults(ret *ast.ReturnStmt, line, col int) {
	if p.results != nil && !ret.Fail {
		ret.Final = true
		ret.Values = p.resultIdents(p.results, line, col)
	}
}
