package parser

import (
	"strconv"
	"strings"

	"github.com/Gui97p/wisp/internal/ast"
	"github.com/Gui97p/wisp/internal/diag"
	"github.com/Gui97p/wisp/internal/lexer"
)

type Parser struct {
	l *lexer.Lexer

	current lexer.Token
	peek    lexer.Token

	errors diag.List

	allowStructLiteral bool
	captureAllowed     bool
	guards             map[*ast.ForStmt]*forGuard
	placed             map[ast.Declaration]bool
	captureCount       int
	switchNameCount    int
	cVariadic          bool
	native             *nativeHeader
	nakedTag           bool
	spread             bool
	typeOperands       bool
	labelKinds         []labelKind
	elseColon          bool
	nameResults        bool
	externHeader       bool
	arrowCapture       bool
	resultNames        []ast.Param
	results            []ast.Param
}

type labelKind struct {
	name string
	kind string
}

func (p *Parser) kindOfLabel(name string) string {
	for i := len(p.labelKinds) - 1; i >= 0; i-- {
		if p.labelKinds[i].name == name {
			return p.labelKinds[i].kind
		}
	}
	return ""
}

func NewParser(l *lexer.Lexer) *Parser {
	p := &Parser{l: l, allowStructLiteral: true}

	p.advance()
	p.advance()

	return p
}

func (p *Parser) currentIdentPos() (line, col, endLine, endCol int) {
	line, col = p.current.Line, p.current.Column
	endLine, endCol = p.currentEnd()
	return
}

func (p *Parser) currentPosition() ast.Position {
	line, col, endLine, endCol := p.currentIdentPos()
	return ast.Position{Line: line, Col: col, EndLine: endLine, EndCol: endCol}
}

func (p *Parser) currentEnd() (int, int) {
	if p.current.EndLine != 0 {
		return p.current.EndLine, p.current.EndColumn
	}

	lit := p.current.Literal
	if lit == "" {
		return p.current.Line, p.current.Column
	}

	if idx := strings.LastIndexByte(lit, '\n'); idx >= 0 {
		lines := strings.Count(lit, "\n")
		lastLineLen := len(lit) - idx - 1
		return p.current.Line + lines, lastLineLen
	}

	return p.current.Line, p.current.Column + len(lit) - 1
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}

	p.parseDirectives(program)

	for p.current.Type != lexer.TOKEN_EOF {
		decls := p.parseDeclaration()
		program.Declarations = append(program.Declarations, decls...)
		p.advance()
	}

	program.Doc = p.moduleDoc(program)
	return program
}

func (p *Parser) advance() {
	p.current = p.peek
	p.peek = p.l.NextToken()

	if p.peek.Type == lexer.TOKEN_ILLEGAL {
		p.errorf("illegal expression: %s", p.peek.Literal)
	}
}

func (p *Parser) expect(t lexer.TokenType) bool {
	if p.peek.Type != t {
		p.errorExpected(t, p.peek.Type)
		return false
	}

	p.advance()
	return true
}

func (p *Parser) checkReservedName(name string) bool {
	if strings.HasPrefix(name, "__wisp") {
		p.error("declaration cannot start with __wisp prefix")
		return false
	}
	return true
}

func intLiteralBase(lit string) int {
	charset := "0x0X0b0B0o0O"
	if len(lit) > 2 && strings.Contains(charset, lit[:2]) {
		return 0
	}
	return 10
}

func (p *Parser) parseIntLiteral(lit string) (int64, error) {
	return strconv.ParseInt(lit, intLiteralBase(lit), 64)
}

func (p *Parser) parseUintLiteral(lit string) (uint64, error) {
	return strconv.ParseUint(lit, intLiteralBase(lit), 64)
}

func (p *Parser) endStatement() {
	if p.peek.Type == lexer.TOKEN_SEMICOLON {
		p.advance()
		return
	}
	if p.elseColon && p.peek.Type == lexer.TOKEN_COLON {
		return
	}
	p.errorExpected(lexer.TOKEN_SEMICOLON, p.peek.Type)
}
