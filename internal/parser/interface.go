package parser

import (
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
)

func (p *Parser) parseInterfaceDeclaration() *ast.InterfaceDecl {
	decl := &ast.InterfaceDecl{}

	selector, at, ok := p.optionalSelector()
	if !ok {
		return nil
	}
	decl.Selector, decl.SelectorAt = selector, at

	if !p.expect(lexer.TOKEN_IDENT) {
		p.error("expected interface name in declaration")
		return nil
	}
	decl.Name = p.current.Literal
	if !p.checkReservedName(decl.Name) {
		return nil
	}

	typeParams, ok := p.optionalTypeParams()
	if !ok {
		return nil
	}
	decl.TypeParams = typeParams

	if p.peek.Type == lexer.TOKEN_IMPLEMENTS {
		p.error("an interface does not implement another: compose interfaces with &, as in interface ReadWriter { Reader & Writer }")
		return nil
	}

	if !p.expect(lexer.TOKEN_LBRACE) {
		return nil
	}

	for p.peek.Type != lexer.TOKEN_RBRACE && p.peek.Type != lexer.TOKEN_EOF {
		p.advance()
		doc := p.docBefore(p.current.Line)

		inline := false
		if p.current.Type == lexer.TOKEN_INLINE {
			inline = true
			if !p.expect(lexer.TOKEN_FUNC) {
				return nil
			}
			if p.peek.Type != lexer.TOKEN_LPAREN {
				p.error("only a method with a body can be inline: write the receiver, as in inline func (Writer w) name()")
				return nil
			}
		}

		if p.current.Type == lexer.TOKEN_FUNC && p.peek.Type == lexer.TOKEN_LPAREN {
			provided := p.parseProvidedMethod(decl, doc)
			if provided != nil {
				provided.Inline = inline
			}
			if provided == nil {
				return nil
			}
			decl.Provided = append(decl.Provided, provided)
			if p.peek.Type == lexer.TOKEN_SEMICOLON {
				p.advance()
			}
			continue
		}

		if p.current.Type == lexer.TOKEN_FUNC {
			method := p.parseInterfaceMethod(doc)
			if method == nil {
				return nil
			}
			decl.Methods = append(decl.Methods, *method)
			continue
		}

		if p.current.Type != lexer.TOKEN_FUNC {
			if field, ok := p.tryInterfaceField(doc); ok {
				decl.Fields = append(decl.Fields, field)
				continue
			}
		}

		if decl.Constraint != nil {
			p.error("an interface has one type expression: join the parts with & or |")
			return nil
		}
		constraint := p.parseConstraint()
		if constraint == nil {
			return nil
		}
		decl.Constraint = constraint
		if p.peek.Type == lexer.TOKEN_SEMICOLON {
			p.advance()
		}
	}

	if !p.expect(lexer.TOKEN_RBRACE) {
		return nil
	}

	return decl
}

func (p *Parser) parseInterfaceMethod(doc string) *ast.InterfaceMethod {
	method := &ast.InterfaceMethod{Doc: doc}
	start := p.currentPosition()

	if !p.expect(lexer.TOKEN_IDENT) {
		return nil
	}
	method.Name = p.current.Literal
	method.NameAt = p.currentPosition()
	if !p.checkReservedName(method.Name) {
		return nil
	}

	if p.peek.Type == lexer.TOKEN_LT {
		p.error("an interface method cannot take type parameters: put them on the interface")
		return nil
	}

	if !p.expect(lexer.TOKEN_LPAREN) {
		return nil
	}
	method.Params = p.parseFuncParamList()
	if p.cVariadic {
		p.cVariadic = false
		p.error("a variadic without a name is only for extern functions")
		return nil
	}
	if !p.expect(lexer.TOKEN_RPAREN) {
		return nil
	}

	if p.peek.Type == lexer.TOKEN_SEMICOLON || p.peek.Type == lexer.TOKEN_RBRACE {
		method.ReturnTypes = []ast.TypeRef{}
	} else {
		p.advance()
		types, fallible, ok := p.parseReturnSpec(true, false)
		if !ok {
			return nil
		}
		method.ReturnTypes = types
		method.Fallible = fallible
		if p.peek.Type == lexer.TOKEN_IDENT {
			p.advance()
			p.errorfNoSync("the results of an interface method have no names: they are named where the method is written")
		}
	}

	endLine, endCol := p.currentEnd()
	method.At = ast.Position{Line: start.Line, Col: start.Col, EndLine: endLine, EndCol: endCol}

	if p.peek.Type == lexer.TOKEN_RBRACE {
		p.errorExpected(lexer.TOKEN_SEMICOLON, lexer.TOKEN_RBRACE)
		return method
	}
	p.endStatement()
	return method
}

func (p *Parser) parseConstraint() *ast.Constraint {
	left := p.constraintAnd()
	for left != nil && p.peek.Type == lexer.TOKEN_PIPE {
		p.advance()
		p.advance()
		right := p.constraintAnd()
		if right == nil {
			return nil
		}
		left = &ast.Constraint{Kind: ast.ConstraintOr, Left: left, Right: right, At: joinAt(left.At, right.At)}
	}
	return left
}

func (p *Parser) constraintAnd() *ast.Constraint {
	left := p.constraintNot()
	for left != nil && p.peek.Type == lexer.TOKEN_AMP {
		p.advance()
		p.advance()
		right := p.constraintNot()
		if right == nil {
			return nil
		}
		left = &ast.Constraint{Kind: ast.ConstraintAnd, Left: left, Right: right, At: joinAt(left.At, right.At)}
	}
	return left
}

func (p *Parser) constraintNot() *ast.Constraint {
	start := p.currentPosition()

	switch p.current.Type {
	case lexer.TOKEN_NOT:
		p.advance()
		inner := p.constraintNot()
		if inner == nil {
			return nil
		}
		return &ast.Constraint{Kind: ast.ConstraintNot, Left: inner, At: joinAt(start, inner.At)}
	case lexer.TOKEN_LPAREN:
		p.advance()
		inner := p.parseConstraint()
		if inner == nil || !p.expect(lexer.TOKEN_RPAREN) {
			return nil
		}
		return inner
	}

	if !p.isPointerType() {
		p.errorType(p.current.Type)
		return nil
	}
	ref := p.parseTypeDefinitionPrefix()
	if ref == nil {
		return nil
	}
	endLine, endCol := p.currentEnd()
	return &ast.Constraint{Kind: ast.ConstraintType, Type: ref, At: ast.Position{Line: start.Line, Col: start.Col, EndLine: endLine, EndCol: endCol}}
}

func joinAt(from, to ast.Position) ast.Position {
	return ast.Position{Line: from.Line, Col: from.Col, EndLine: to.EndLine, EndCol: to.EndCol}
}

func (p *Parser) optionalImplements() ([]ast.TypeRef, bool) {
	if p.peek.Type != lexer.TOKEN_IMPLEMENTS {
		return nil, true
	}
	p.advance()

	var refs []ast.TypeRef
	for {
		p.advance()
		if !p.isPointerType() {
			p.errorType(p.current.Type)
			return nil, false
		}
		ref := p.parseTypeDefinitionPrefix()
		if ref == nil {
			return nil, false
		}
		refs = append(refs, *ref)
		if p.peek.Type != lexer.TOKEN_COMMA {
			return refs, true
		}
		p.advance()
	}
}

func (p *Parser) parseProvidedMethod(iface *ast.InterfaceDecl, doc string) *ast.FuncDecl {
	line, col := p.current.Line, p.current.Column
	fd := p.parseFunc(false)
	if fd == nil {
		return nil
	}
	endLine, endCol := p.currentEnd()

	at := ast.Position{Line: fd.Receiver.Line, Col: fd.Receiver.Col, EndLine: fd.Receiver.EndLine, EndCol: fd.Receiver.EndCol}
	ref := fd.Receiver.Type
	switch {
	case ref.Module != "" || ref.Name != iface.Name || len(ref.Layers) > 0:
		p.errorAt(at, "the receiver of a method with a body is the interface itself: write (%s name)", iface.Name)
		return nil
	case len(iface.TypeParams) != len(ref.Args):
		p.errorAt(at, "the receiver repeats the type parameters of the interface: write %s<%s>", iface.Name, paramNames(iface.TypeParams))
		return nil
	}

	self := ast.TypeParam{
		Name:       "Self",
		Constraint: &ast.Constraint{Kind: ast.ConstraintType, Type: &ref},
		At:         at,
	}
	params := append([]ast.TypeParam{}, fd.TypeParams...)
	params = append(params, iface.TypeParams...)
	params = append(params, self)

	receiver := *fd.Receiver
	if receiver.Name == "" {
		receiver.Name = "_"
	}
	receiver.Type = ast.TypeRef{Name: "Self"}

	hidden := &ast.FuncDecl{
		Tagged:      fd.Tagged,
		Doc:         doc,
		Name:        iface.Name + "__" + fd.Name,
		TypeParams:  params,
		Params:      append([]ast.Param{receiver}, fd.Params...),
		ReturnTypes: fd.ReturnTypes,
		Fallible:    fd.Fallible,
		Inline:      fd.Inline,
		Body:        fd.Body,
		NameAt:      fd.NameAt,
		MethodOf:    fd.Name,
		ProvidedBy:  ref.String(),
	}
	hidden.SetPos(line, col)
	hidden.SetEndPos(endLine, endCol)
	if p.placed == nil {
		p.placed = map[ast.Declaration]bool{}
	}
	p.placed[hidden] = true
	return hidden
}

func paramNames(params []ast.TypeParam) string {
	names := make([]string, len(params))
	for i, param := range params {
		names[i] = param.Name
	}
	return strings.Join(names, ", ")
}

func (p *Parser) tryInterfaceField(doc string) (ast.InterfaceField, bool) {
	cp := p.checkpoint()
	start := p.currentPosition()
	ref := p.parseTypeDefinitionPrefix()
	if ref == nil || p.peek.Type != lexer.TOKEN_IDENT {
		p.restore(cp)
		return ast.InterfaceField{}, false
	}
	p.advance()
	field := ast.InterfaceField{Name: p.current.Literal, Doc: doc, Type: *ref, NameAt: p.currentPosition()}
	if !p.checkReservedName(field.Name) {
		return field, true
	}
	endLine, endCol := p.currentEnd()
	field.At = ast.Position{Line: start.Line, Col: start.Col, EndLine: endLine, EndCol: endCol}
	if p.peek.Type == lexer.TOKEN_RBRACE {
		p.errorExpected(lexer.TOKEN_SEMICOLON, lexer.TOKEN_RBRACE)
		return field, true
	}
	p.endStatement()
	return field, true
}
