package parser

import (
	"github.com/Gui97p/wisp/internal/lexer"
)

type Precedence int

const (
	LOWEST     Precedence = iota
	TERNARY               // if c => a : b
	RANGE                 // a..b
	OR                    // ||
	AND                   // &&
	EQUALITY              // == !=
	COMPARISON            // < <= > >=
	BIT_OR                // |
	BIT_XOR               // ^
	BIT_AND               // &
	SHIFT                 // << >>
	SUM                   // + -
	PRODUCT               // * / %
	PREFIX                // -x !x
	CALL                  // fn(...)
	INDEX                 // x[0]
	MEMBER                // x.field
)

var precedences = map[lexer.TokenType]Precedence{
	lexer.TOKEN_COALESCE: TERNARY,

	lexer.TOKEN_RANGE:      RANGE,
	lexer.TOKEN_RANGE_OPEN: RANGE,

	lexer.TOKEN_OR:  OR,
	lexer.TOKEN_AND: AND,

	lexer.TOKEN_PIPE: BIT_OR,
	lexer.TOKEN_XOR:  BIT_XOR,
	lexer.TOKEN_AMP:  BIT_AND,

	lexer.TOKEN_EQUAL:     EQUALITY,
	lexer.TOKEN_NOT_EQUAL: EQUALITY,

	lexer.TOKEN_IN:     COMPARISON,
	lexer.TOKEN_NOT_IN: COMPARISON,
	lexer.TOKEN_LT:     COMPARISON,
	lexer.TOKEN_LTE:    COMPARISON,
	lexer.TOKEN_GT:     COMPARISON,
	lexer.TOKEN_GTE:    COMPARISON,

	lexer.TOKEN_SHIFT_LEFT:  SHIFT,
	lexer.TOKEN_SHIFT_RIGHT: SHIFT,

	lexer.TOKEN_PLUS:  SUM,
	lexer.TOKEN_MINUS: SUM,

	lexer.TOKEN_STAR:    PRODUCT,
	lexer.TOKEN_SLASH:   PRODUCT,
	lexer.TOKEN_PERCENT: PRODUCT,

	lexer.TOKEN_NOT:           CALL,
	lexer.TOKEN_QUESTION_MARK: CALL,
	lexer.TOKEN_DOT_QUESTION:  CALL,
	lexer.TOKEN_LPAREN:        CALL,
	lexer.TOKEN_LBRACE:        CALL,
	lexer.TOKEN_LBRACKET:      INDEX,
	lexer.TOKEN_DOT:           MEMBER,
	lexer.TOKEN_AT:            MEMBER,
}

func (p *Parser) currentPrecedence() Precedence {
	if prec, ok := precedences[p.current.Type]; ok {
		return prec
	}
	return LOWEST
}

func (p *Parser) peekPrecedence() Precedence {
	if prec, ok := precedences[p.peek.Type]; ok {
		return prec
	}
	return LOWEST
}
