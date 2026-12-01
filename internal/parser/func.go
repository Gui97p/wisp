package parser

import (
	"fmt"
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
	"slices"
)

func (p *Parser) parseFuncDeclaration() *ast.FuncDecl {
	return p.parseFunc(false)
}

func (p *Parser) parseInlineDeclaration() *ast.FuncDecl {
	if p.peek.Type == lexer.TOKEN_NATIVE {
		p.advance()
		decl := p.parseNativeDeclaration()
		if decl == nil {
			return nil
		}
		decl.Inline = true
		return decl
	}

	if !p.expect(lexer.TOKEN_FUNC) {
		return nil
	}

	decl := p.parseFunc(false)
	if decl == nil {
		return nil
	}
	decl.Inline = true
	return decl
}

func (p *Parser) externBlockAhead() bool {
	return p.current.Type == lexer.TOKEN_EXTERN && (p.peek.Type == lexer.TOKEN_STRING_LITERAL || p.peek.Type == lexer.TOKEN_LBRACE)
}

func (p *Parser) parseExternType() *ast.StructDecl {
	if !p.expect(lexer.TOKEN_IDENT) {
		return nil
	}
	decl := &ast.StructDecl{Name: p.current.Literal, Opaque: true}
	if !p.checkReservedName(decl.Name) {
		return nil
	}
	if p.peek.Type == lexer.TOKEN_LBRACE || p.peek.Type == lexer.TOKEN_LT {
		p.error("an extern type has no fields and no type parameters: it is only a name for what C keeps behind a pointer")
		return nil
	}
	p.endStatement()
	return decl
}

func (p *Parser) parseExternBlock(exported bool) []ast.Declaration {
	p.advance()
	prefix := ""
	if p.current.Type == lexer.TOKEN_STRING_LITERAL {
		prefix = p.current.Literal
		if !p.expect(lexer.TOKEN_LBRACE) {
			return nil
		}
	}
	p.advance()

	decls := []ast.Declaration{}
	for p.current.Type != lexer.TOKEN_RBRACE {
		if p.current.Type == lexer.TOKEN_EOF {
			p.error("the extern block is not closed: expected }")
			return nil
		}
		doc := p.docBefore(p.current.Line)
		tags, ok := p.parseTags()
		if !ok {
			return nil
		}
		line, col := p.current.Line, p.current.Column

		var decl ast.Declaration
		switch p.current.Type {
		case lexer.TOKEN_FUNC:
			fd := p.parseFunc(true)
			if fd == nil {
				return nil
			}
			if fd.Receiver != nil {
				p.error("an extern function cannot have a receiver")
				return nil
			}
			fd.Extern = true
			fd.Exported = exported
			fd.ExternName = prefix + fd.Name
			decl = fd
		case lexer.TOKEN_TYPE:
			sd := p.parseExternType()
			if sd == nil {
				return nil
			}
			sd.Exported = exported
			decl = sd
		default:
			p.errorf("an extern block holds functions and types: expected func or type, got %s", p.current.Type.DisplayName())
			return nil
		}

		if len(tags) > 0 {
			tagged, can := decl.(ast.Tags)
			if !can {
				p.errorAt(tags[0].At, "this declaration cannot take tags")
				return nil
			}
			tagged.SetTags(tags)
			if fd, isFunc := decl.(*ast.FuncDecl); isFunc {
				applySymbolTag(fd)
			}
		}
		setDoc(decl, doc)
		decl.SetPos(line, col)
		decl.SetEndPos(p.currentEnd())
		decls = append(decls, decl)
		if p.placed == nil {
			p.placed = map[ast.Declaration]bool{}
		}
		p.placed[decl] = true
		p.advance()
	}
	return decls
}

func (p *Parser) parseExternDeclaration() *ast.FuncDecl {
	if !p.expect(lexer.TOKEN_FUNC) {
		return nil
	}

	decl := p.parseFunc(true)
	if decl == nil {
		return nil
	}
	if decl.Receiver != nil {
		p.error("an extern function cannot have a receiver")
		return nil
	}

	decl.Extern = true
	return decl
}

func (p *Parser) parseFunc(extern bool) *ast.FuncDecl {
	decl := &ast.FuncDecl{}
	var results []ast.Param

	if p.native == nil {
		selector, at, ok := p.optionalSelector()
		if !ok {
			return nil
		}
		decl.Selector, decl.SelectorAt = selector, at
	}

	if p.peek.Type == lexer.TOKEN_LPAREN {
		p.advance()
		p.advance()

		ref := p.parseTypeDefinitionPrefix()
		if ref == nil {
			return nil
		}

		var name string
		var line, col, endLine, endCol int
		if p.peek.Type == lexer.TOKEN_IDENT {
			p.advance()
			name = p.current.Literal
			line, col, endLine, endCol = p.currentIdentPos()

			if !p.checkReservedName(name) {
				return nil
			}

		}
		decl.Receiver = &ast.Param{Name: name, Type: *ref, Line: line, Col: col, EndLine: endLine, EndCol: endCol}

		if !p.expect(lexer.TOKEN_RPAREN) {
			return nil
		}
	}

	if !p.expect(lexer.TOKEN_IDENT) {
		p.errorExpected(lexer.TOKEN_IDENT, p.current.Type)
		return nil
	}
	decl.Name = p.current.Literal
	line, col, endLine, endCol := p.currentIdentPos()
	decl.NameAt = ast.Position{Line: line, Col: col, EndLine: endLine, EndCol: endCol}

	if !p.checkReservedName(decl.Name) {
		return nil
	}

	typeParams, ok := p.optionalTypeParams()
	if !ok {
		return nil
	}
	decl.TypeParams = typeParams

	if !p.expect(lexer.TOKEN_LPAREN) {
		return nil
	}
	decl.Params = p.parseFuncParamList()
	if p.cVariadic {
		p.cVariadic = false
		if !extern {
			p.error("a variadic without a name is only for extern functions")
			return nil
		}
		decl.CVariadic = true
	}

	if !p.expect(lexer.TOKEN_RPAREN) {
		return nil
	}

	if p.native != nil {
		return p.finishNative(decl)
	}

	if p.peek.Type == lexer.TOKEN_LBRACE || p.peek.Type == lexer.TOKEN_ARROW || p.peek.Type == lexer.TOKEN_SEMICOLON || p.peek.Type == lexer.TOKEN_AS {
		decl.ReturnTypes = []ast.TypeRef{}
	} else {
		p.advance()
		p.nameResults = true
		types, fallible, ok := p.parseReturnSpec(true, extern)
		p.nameResults = false
		if !ok {
			return nil
		}
		decl.ReturnTypes = types
		decl.Fallible = fallible
		results = p.resultNames
		p.resultNames = nil
	}

	if p.peek.Type == lexer.TOKEN_AS {
		p.advance()
		p.error("as on a function was replaced by the #symbol tag: write #symbol(\"name\") on the line before it")
		return nil
	}
	if extern {
		decl.ExternName = decl.Name
		if len(results) == 1 && results[0].Name != "" && results[0].Name != "_" {
			decl.ResultName = results[0].Name
			decl.ResultAt = ast.Position{Line: results[0].Line, Col: results[0].Col, EndLine: results[0].EndLine, EndCol: results[0].EndCol}
		}
	}

	if extern {
		if p.peek.Type == lexer.TOKEN_LBRACE || p.peek.Type == lexer.TOKEN_ARROW {
			p.error("an extern function is defined in C and cannot have a body")
			return nil
		}
		p.endStatement()
		return decl
	}

	if p.peek.Type == lexer.TOKEN_SEMICOLON {
		p.errorf("function %s has no body: declare a function defined in C with extern", decl.Name)
		p.advance()
		return nil
	}

	lowered, ok := p.checkResultNames(decl, results)
	if !ok {
		p.skipDeclaration()
		return nil
	}
	previous := p.results
	p.results = lowered
	defer func() { p.results = previous }()

	if p.peek.Type == lexer.TOKEN_ARROW && slices.ContainsFunc(lowered, func(r ast.Param) bool { return r.Init != nil }) {
		p.advance()
		p.error("a result with a starting value needs a block: after `=>` the reader takes what follows as the value of the result, and here it is only what the function does")
		p.skipDeclaration()
		return nil
	}

	if p.peek.Type == lexer.TOKEN_ARROW {
		p.advance()
		line, col := p.current.Line, p.current.Column

		var stmt ast.Statement
		if len(decl.ReturnTypes) == 0 {
			p.advance()
			stmt = p.parseStatement()
		} else if lowered != nil {
			stmt = p.parseNamedArrow()
		} else {
			stmt = p.parseReturnStatement()
		}
		if stmt != nil {
			stmt.SetPos(line, col)
			stmt.SetEndPos(p.currentEnd())
			decl.Body = &ast.BlockStmt{Statements: []ast.Statement{stmt}}
			decl.Body.SetPos(line, col)
			decl.Body.SetEndPos(p.currentEnd())
		}
	} else {
		if !p.expect(lexer.TOKEN_LBRACE) {
			return nil
		}
		decl.Body = p.parseBlockStatement()

		if p.peek.Type != lexer.TOKEN_RBRACE {
			p.errorfNoSync("expected '%s' got '%s'", lexer.TOKEN_RBRACE.DisplayName(), p.peek.Type.DisplayName())
		} else {
			p.advance()
		}
	}

	if lowered != nil && decl.Body != nil {
		p.lowerResults(decl.Body, lowered)
	}

	return decl
}

func (p *Parser) parseAnyVariadic(params []ast.Param) []ast.Param {
	if !p.expect(lexer.TOKEN_IDENT) {
		return nil
	}

	name := p.current.Literal
	line, col, endLine, endCol := p.currentIdentPos()
	if !p.checkReservedName(name) {
		return nil
	}

	return append(params, ast.Param{
		Name:     name,
		Variadic: true,
		Any:      true,
		Line:     line, Col: col, EndLine: endLine, EndCol: endCol,
	})
}

func (p *Parser) parseFuncParamList() []ast.Param {
	params := []ast.Param{}
	p.cVariadic = false

	if p.peek.Type == lexer.TOKEN_RPAREN {
		return params
	}

	var currentType ast.TypeRef

	p.advance()
	for (p.peek.Type != lexer.TOKEN_RPAREN || p.current.Type == lexer.TOKEN_LPAREN) && p.peek.Type != lexer.TOKEN_EOF {
		isConst := false
		if p.current.Type == lexer.TOKEN_CONST {
			isConst = true
			p.advance()
		}
		if p.current.Type == lexer.TOKEN_VARIADIC {
			return p.parseAnyVariadic(params)
		}
		if !p.isPointerType() {
			p.errorType(p.current.Type)
			return params
		}
		ref := p.parseTypeDefinitionPrefix()
		if ref == nil {
			return params
		}
		p.advance()
		currentType = *ref

		if p.current.Type == lexer.TOKEN_VARIADIC {
			if !p.expect(lexer.TOKEN_IDENT) {
				return nil
			}

			line, col, endLine, endCol := p.currentIdentPos()
			params = append(params, ast.Param{
				Name:     p.current.Literal,
				Type:     currentType,
				Variadic: true,
				Line:     line, Col: col, EndLine: endLine, EndCol: endCol,
			})
			return params
		}

		if p.current.Type != lexer.TOKEN_IDENT {
			p.errorExpected(lexer.TOKEN_IDENT, p.current.Type)
			return params
		}
		name := p.current.Literal
		line, col, endLine, endCol := p.currentIdentPos()

		if !p.checkReservedName(name) {
			return nil
		}

		params = append(params, ast.Param{
			Name:  name,
			Type:  currentType,
			Const: isConst,
			Line:  line, Col: col, EndLine: endLine, EndCol: endCol,
		})

		for p.peek.Type == lexer.TOKEN_COMMA {
			p.advance()
			p.advance()

			if p.current.Type == lexer.TOKEN_LPAREN || p.current.Type == lexer.TOKEN_STAR || p.current.Type == lexer.TOKEN_QUESTION_MARK || p.current.Type == lexer.TOKEN_LBRACKET || p.current.Type == lexer.TOKEN_CONST ||
				(p.isStartType() && (p.peek.Type == lexer.TOKEN_IDENT || p.peek.Type == lexer.TOKEN_STAR || p.peek.Type == lexer.TOKEN_VARIADIC || p.peek.Type == lexer.TOKEN_DOT || p.peek.Type == lexer.TOKEN_LT)) {
				break
			}

			if p.current.Type == lexer.TOKEN_VARIADIC {
				if p.peek.Type == lexer.TOKEN_RPAREN {
					p.cVariadic = true
					return params
				}
				return p.parseAnyVariadic(params)
			}

			if p.current.Type != lexer.TOKEN_IDENT {
				p.errorExpected(lexer.TOKEN_IDENT, p.current.Type)
				return params
			}
			name := p.current.Literal
			line, col, endLine, endCol := p.currentIdentPos()

			if !p.checkReservedName(name) {
				return nil
			}

			params = append(params, ast.Param{
				Name:  name,
				Type:  currentType,
				Const: isConst,
				Line:  line, Col: col, EndLine: endLine, EndCol: endCol,
			})
		}
	}

	return params
}

func (p *Parser) parseReturnSpec(header, extern bool) ([]ast.TypeRef, bool, bool) {
	fallible := false
	if p.current.Type == lexer.TOKEN_NOT {
		fallible = true
		switch p.peek.Type {
		case lexer.TOKEN_LBRACE, lexer.TOKEN_ARROW, lexer.TOKEN_SEMICOLON:
			return []ast.TypeRef{}, true, true
		}
		p.advance()
	}

	types := p.parseReturnTypes(header, extern)
	if types == nil {
		return nil, false, false
	}
	return types, fallible, true
}

func (p *Parser) parseResultName(ref *ast.TypeRef, named bool) bool {
	if !named || p.peek.Type != lexer.TOKEN_IDENT {
		p.resultNames = append(p.resultNames, ast.Param{Type: *ref})
		return true
	}
	p.advance()
	name := p.current.Literal
	line, col, endLine, endCol := p.currentIdentPos()
	if name != "_" && !p.checkReservedName(name) {
		return false
	}
	result := ast.Param{Name: name, Type: *ref, Line: line, Col: col, EndLine: endLine, EndCol: endCol}
	if p.peek.Type == lexer.TOKEN_ASSIGN {
		if p.externHeader {
			p.error("the result of an extern function has no starting value: C gives it")
			return false
		}
		p.advance()
		p.advance()
		prevStruct := p.allowStructLiteral
		p.allowStructLiteral = false
		result.Init = p.parseExpression()
		p.allowStructLiteral = prevStruct
		if result.Init == nil {
			return false
		}
	}
	p.resultNames = append(p.resultNames, result)
	return true
}

func (p *Parser) parseReturnTypes(header, extern bool) []ast.TypeRef {
	returnTypes := []ast.TypeRef{}
	named := p.nameResults
	p.nameResults = false
	p.resultNames = nil
	p.externHeader = extern
	defer func() { p.externHeader = false }()

	if p.current.Type == lexer.TOKEN_LPAREN {
		if p.looksLikeFuncTypeReturn(header, extern) {
			ref := p.parseFuncTypePrefix()
			if ref == nil {
				return nil
			}
			return []ast.TypeRef{*ref}
		}

		for {
			p.advance()

			rType := p.parseTypeDefinitionPrefix()
			if rType == nil {
				return nil
			}

			returnTypes = append(returnTypes, *rType)
			if !p.parseResultName(rType, named) {
				return nil
			}

			if p.peek.Type == lexer.TOKEN_COMMA {
				p.advance()
				continue
			}

			if !p.expect(lexer.TOKEN_RPAREN) {
				return nil
			}

			return returnTypes
		}
	} else if p.isStartType() || p.current.Type == lexer.TOKEN_STAR || p.current.Type == lexer.TOKEN_QUESTION_MARK {
		rType := p.parseTypeDefinitionPrefix()
		if rType == nil {
			return nil
		}

		returnTypes = append(returnTypes, *rType)
		if !p.parseResultName(rType, named) {
			return nil
		}
		return returnTypes
	} else {
		p.errorType(p.current.Type)
		return returnTypes
	}
}

func (p *Parser) parseFuncTypePrefix() *ast.TypeRef {
	ref := &ast.TypeRef{IsFunc: true}

	if p.peek.Type != lexer.TOKEN_RPAREN {
		p.advance()
		for {
			if !p.isPointerType() {
				p.errorType(p.current.Type)
				return nil
			}
			paramType := p.parseTypeDefinitionPrefix()
			if paramType == nil {
				return nil
			}
			ref.FuncParams = append(ref.FuncParams, *paramType)

			if p.peek.Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
			p.advance()
		}
	}

	if !p.expect(lexer.TOKEN_RPAREN) {
		return nil
	}

	if p.peek.Type != lexer.TOKEN_ARROW {
		return ref
	}
	p.advance()
	p.advance()

	if p.current.Type == lexer.TOKEN_LPAREN && p.peek.Type == lexer.TOKEN_RPAREN {
		p.advance()
		ref.FuncReturns = []ast.TypeRef{}
		return ref
	}

	types, fallible, ok := p.parseReturnSpec(false, false)
	if !ok {
		return nil
	}
	ref.FuncReturns = types
	ref.FuncFallible = fallible
	return ref
}

func (p *Parser) parseNamedArrow() ast.Statement {
	cp := p.checkpoint()
	stmt := p.parseReturnStatement()
	if ret, ok := stmt.(*ast.ReturnStmt); ok && (len(p.errors) == cp.errorsLen || !startsAssignment(p.peek.Type)) {
		ret.Arrow = true
		return ret
	}
	p.restore(cp)
	p.advance()
	return p.parseStatement()
}

func (p *Parser) checkResultNames(decl *ast.FuncDecl, results []ast.Param) ([]ast.Param, bool) {
	named := 0
	for _, result := range results {
		if result.Name != "" {
			named++
		}
	}
	if named == 0 {
		return nil, true
	}
	if named != len(results) {
		for _, result := range results {
			if result.Name == "" {
				p.error("name every result or none: write _ for the one that needs no name")
				return nil, false
			}
		}
	}

	taken := map[string]bool{}
	if decl.Receiver != nil && decl.Receiver.Name != "" {
		taken[decl.Receiver.Name] = true
	}
	for _, param := range decl.Params {
		taken[param.Name] = true
	}
	lowered := make([]ast.Param, len(results))
	for i, result := range results {
		lowered[i] = result
		if result.Name == "_" {
			lowered[i].Name = fmt.Sprintf("_result%d", i)
			continue
		}
		if taken[result.Name] {
			p.errorAt(ast.Position{Line: result.Line, Col: result.Col, EndLine: result.EndLine, EndCol: result.EndCol}, "%s is already a parameter or a result of this function", result.Name)
			return nil, false
		}
		taken[result.Name] = true
	}
	return lowered, true
}

func (p *Parser) resultIdents(results []ast.Param, line, col int) []ast.Expression {
	values := make([]ast.Expression, len(results))
	for i, result := range results {
		ident := &ast.IdentLiteral{Value: result.Name}
		ident.SetPos(line, col)
		ident.SetEndPos(line, col)
		values[i] = ident
	}
	return values
}

func (p *Parser) lowerResults(body *ast.BlockStmt, results []ast.Param) {
	var prelude []ast.Statement
	for _, result := range results {
		init := result.Init
		result.Init = nil
		decl := &ast.VarStmt{Vars: []ast.Param{result}, Result: true, Named: true}
		if init != nil {
			decl.Values = []ast.Expression{init}
		}
		decl.SetPos(result.Line, result.Col)
		decl.SetEndPos(result.EndLine, result.EndCol)
		prelude = append(prelude, decl)
	}

	if n := len(body.Statements); n == 0 || !isPlainReturn(body.Statements[n-1]) {
		endLine, endCol := body.EndPosition()
		ret := &ast.ReturnStmt{Implicit: true, Final: true, Values: p.resultIdents(results, endLine, endCol)}
		ret.SetPos(endLine, endCol)
		ret.SetEndPos(endLine, endCol)
		body.Statements = append(body.Statements, ret)
	}
	body.Statements = append(prelude, body.Statements...)
}

func isPlainReturn(stmt ast.Statement) bool {
	ret, ok := stmt.(*ast.ReturnStmt)
	return ok && !ret.Arrow
}

func startsAssignment(t lexer.TokenType) bool {
	switch t {
	case lexer.TOKEN_ASSIGN, lexer.TOKEN_PLUS_ASSIGN, lexer.TOKEN_MINUS_ASSIGN, lexer.TOKEN_STAR_ASSIGN, lexer.TOKEN_SLASH_ASSIGN,
		lexer.TOKEN_PERCENT_ASSIGN, lexer.TOKEN_AMP_ASSIGN, lexer.TOKEN_PIPE_ASSIGN, lexer.TOKEN_XOR_ASSIGN,
		lexer.TOKEN_SHIFT_LEFT_ASSIGN, lexer.TOKEN_SHIFT_RIGHT_ASSIGN, lexer.TOKEN_INCREMENT, lexer.TOKEN_DECREMENT, lexer.TOKEN_COMMA:
		return true
	}
	return false
}
