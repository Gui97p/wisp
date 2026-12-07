package parser

import (
	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/lexer"
)

func (p *Parser) atNoteDeclaration() bool {
	return p.current.Type == lexer.TOKEN_IDENT && p.current.Literal == "note" && p.peek.Type == lexer.TOKEN_IDENT
}

func (p *Parser) parseNotes() ([]ast.Note, bool) {
	var notes []ast.Note
	if !p.expect(lexer.TOKEN_LBRACKET) {
		return nil, false
	}
	for {
		if !p.expect(lexer.TOKEN_IDENT) {
			return nil, false
		}
		note := ast.Note{Key: p.current.Literal}
		note.Line, note.Col, note.EndLine, note.EndCol = p.currentIdentPos()
		if !p.expect(lexer.TOKEN_COLON) {
			return nil, false
		}
		for {
			item, ok := p.parseNoteItem()
			if !ok {
				return nil, false
			}
			note.Items = append(note.Items, item)
			if p.peek.Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
		}
		notes = append(notes, note)
		if p.peek.Type == lexer.TOKEN_SEMICOLON {
			p.advance()
			continue
		}
		break
	}
	if !p.expect(lexer.TOKEN_RBRACKET) {
		return nil, false
	}
	return notes, true
}

func (p *Parser) parseNoteItem() (ast.NoteItem, bool) {
	p.advance()
	item := ast.NoteItem{}
	item.Line, item.Col = p.current.Line, p.current.Column
	if p.current.Type == lexer.TOKEN_IDENT {
		switch p.peek.Type {
		case lexer.TOKEN_ASSIGN:
			item.Field = p.current.Literal
			p.advance()
			p.advance()
			item.Value = p.parseExpression()
			if item.Value == nil {
				return item, false
			}
			item.EndLine, item.EndCol = p.currentEnd()
			return item, true
		case lexer.TOKEN_COMMA, lexer.TOKEN_SEMICOLON, lexer.TOKEN_RBRACKET:
			item.Field = p.current.Literal
			item.Flag = true
			item.EndLine, item.EndCol = p.currentEnd()
			return item, true
		}
	}
	item.Value = p.parseExpression()
	if item.Value == nil {
		return item, false
	}
	item.EndLine, item.EndCol = p.currentEnd()
	return item, true
}
