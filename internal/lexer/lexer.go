package lexer

import (
	"strings"
	"unicode/utf8"
)

const EOF byte = 0

type Lexer struct {
	buf []byte

	pos    int
	line   int
	column int

	tokenLine int
	tokenCol  int

	comments     []Comment
	lastTokenEnd int

	marks []Point

	ch byte
}

func NewLexer(buffer []byte) *Lexer {
	l := &Lexer{
		buf:    buffer,
		pos:    0,
		line:   1,
		column: 0,
	}

	if len(buffer) > 0 {
		l.ch = buffer[0]
		l.count()
	} else {
		l.column = 1
	}

	return l
}

func (l *Lexer) NextToken() Token {
	for isSpace(l.ch) {
		l.advance()
	}

	l.tokenLine = l.line
	l.tokenCol = l.column

	var t Token

	switch l.ch {
	case EOF:
		t = l.token(TOKEN_EOF, "end of file")
	case '=':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_EQUAL, "==")
		case '>':
			l.advance()
			t = l.token(TOKEN_ARROW, "=>")
		default:
			t = l.token(TOKEN_ASSIGN, "=")
		}
	case '+':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_PLUS_ASSIGN, "+=")
		case '+':
			l.advance()
			t = l.token(TOKEN_INCREMENT, "++")
		case '%', '|':
			t = l.overflowOperator(TOKEN_PLUS, TOKEN_PLUS_ASSIGN, '+')
		default:
			t = l.token(TOKEN_PLUS, "+")
		}
	case '-':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_MINUS_ASSIGN, "-=")
		case '-':
			l.advance()
			t = l.token(TOKEN_DECREMENT, "--")
		case '%', '|':
			t = l.overflowOperator(TOKEN_MINUS, TOKEN_MINUS_ASSIGN, '-')
		default:
			t = l.token(TOKEN_MINUS, "-")
		}
	case '*':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_STAR_ASSIGN, "*=")
		case '%', '|':
			t = l.overflowOperator(TOKEN_STAR, TOKEN_STAR_ASSIGN, '*')
		default:
			t = l.token(TOKEN_STAR, "*")
		}
	case '/':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_SLASH_ASSIGN, "/=")
		case '/':
			start, startLine := l.pos, l.line
			for l.peek() != '\n' && l.peek() != EOF {
				l.advance()
			}
			l.addComment(start, startLine)
			l.advance()
			return l.NextToken()
		case '*':
			start, startLine := l.pos, l.line
			for {
				if l.peek() == EOF {
					return l.token(TOKEN_ILLEGAL, "unterminated block comment")
				}

				if l.peek() == '*' && l.peekNext() == '/' {
					l.advance()
					l.advance()
					break
				}

				l.advance()
			}
			l.addComment(start, startLine)
			l.advance()
			return l.NextToken()
		default:
			t = l.token(TOKEN_SLASH, "/")
		}
	case '%':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_PERCENT_ASSIGN, "%=")
		default:
			t = l.token(TOKEN_PERCENT, "%")
		}
	case '!':
		if l.peek() == '=' {
			l.advance()
			t = l.token(TOKEN_NOT_EQUAL, "!=")
		} else if l.peek() == 'i' && l.peekNext() == 'n' && !isAlphaNumeric(l.read(l.pos+3)) {
			l.advance()
			l.advance()
			t = l.token(TOKEN_NOT_IN, "!in")
		} else {
			t = l.token(TOKEN_NOT, "!")
		}
	case '>':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_GTE, ">=")
		case '>':
			l.advance()
			if l.peek() == '=' {
				l.advance()
				t = l.token(TOKEN_SHIFT_RIGHT_ASSIGN, ">>=")
			} else {
				t = l.token(TOKEN_SHIFT_RIGHT, ">>")
			}
		default:
			t = l.token(TOKEN_GT, ">")
		}
	case '<':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_LTE, "<=")
		case '<':
			l.advance()
			if l.peek() == '=' {
				l.advance()
				t = l.token(TOKEN_SHIFT_LEFT_ASSIGN, "<<=")
			} else {
				t = l.token(TOKEN_SHIFT_LEFT, "<<")
			}
		default:
			t = l.token(TOKEN_LT, "<")
		}
	case '&':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_AMP_ASSIGN, "&=")
		case '&':
			l.advance()
			t = l.token(TOKEN_AND, "&&")
		default:
			t = l.token(TOKEN_AMP, "&")
		}
	case '|':
		switch l.peek() {
		case '=':
			l.advance()
			t = l.token(TOKEN_PIPE_ASSIGN, "|=")
		case '|':
			l.advance()
			t = l.token(TOKEN_OR, "||")
		default:
			t = l.token(TOKEN_PIPE, "|")
		}
	case '^':
		if l.peek() == '=' {
			l.advance()
			t = l.token(TOKEN_XOR_ASSIGN, "^=")
		} else {
			t = l.token(TOKEN_XOR, "^")
		}
	case '~':
		t = l.token(TOKEN_NXOR, "~")
	case ',':
		t = l.token(TOKEN_COMMA, ",")
	case ';':
		t = l.token(TOKEN_SEMICOLON, ";")
	case ':':
		t = l.token(TOKEN_COLON, ":")
	case '?':
		if l.peek() == '?' {
			l.advance()
			t = l.token(TOKEN_COALESCE, "??")
		} else {
			t = l.token(TOKEN_QUESTION_MARK, "?")
		}
	case '.':
		if l.peek() == '.' {
			l.advance()
			if l.peek() == '.' {
				l.advance()
				t = l.token(TOKEN_VARIADIC, "...")
			} else if l.peek() == '=' {
				l.advance()
				t = l.token(TOKEN_RANGE, "..=")
			} else {
				t = l.token(TOKEN_RANGE_OPEN, "..")
			}
		} else if l.peek() == '?' {
			l.advance()
			t = l.token(TOKEN_DOT_QUESTION, ".?")
		} else if isNumeric(l.peek()) {
			var builder strings.Builder
			builder.WriteString("0.")
			for isNumeric(l.peek()) {
				builder.WriteByte(l.advance())
			}
			l.exponent(&builder)
			t = l.token(TOKEN_FLOAT_LITERAL, builder.String())
		} else {
			t = l.token(TOKEN_DOT, ".")
		}
	case '(':
		t = l.token(TOKEN_LPAREN, "(")
	case ')':
		t = l.token(TOKEN_RPAREN, ")")
	case '{':
		t = l.token(TOKEN_LBRACE, "{")
	case '}':
		t = l.token(TOKEN_RBRACE, "}")
	case '@':
		t = l.token(TOKEN_AT, "@")
	case '#':
		t = l.token(TOKEN_HASH, "#")
	case '[':
		t = l.token(TOKEN_LBRACKET, "[")
	case ']':
		t = l.token(TOKEN_RBRACKET, "]")

	case '"':
		var str strings.Builder
		l.marks = l.marks[:0]
		depth := 0
		var prev, before byte
		for {
			l.advance()

			if l.ch == EOF || isEndLine(l.ch) {
				return l.token(TOKEN_ILLEGAL, "unterminated string")
			}

			if l.ch == '\\' && l.peek() == '"' {
				l.mark(&str, '"')
				l.advance()
				prev, before = '"', 0
				continue
			}

			if l.ch == '\\' && l.peek() == '\\' {
				l.mark(&str, '\\')
				l.advance()
				l.mark(&str, '\\')
				continue
			}

			if l.ch == '"' && depth > 0 && opensNested(prev, before) && l.nestedEnds() {
				l.mark(&str, '"')
				for {
					l.advance()
					if l.ch == '\\' {
						l.mark(&str, '\\')
						l.advance()
						l.mark(&str, l.ch)
						continue
					}
					l.mark(&str, l.ch)
					if l.ch == '"' {
						break
					}
				}
				prev, before = '"', 0
				continue
			}

			if l.ch == '"' {
				break
			}

			switch {
			case l.ch == '{' && depth == 0 && l.peek() == '{', l.ch == '}' && depth == 0 && l.peek() == '}':
				l.mark(&str, l.ch)
				l.advance()
			case l.ch == '{':
				depth++
			case l.ch == '}' && depth > 0:
				depth--
			}

			l.mark(&str, l.ch)
			if l.ch != ' ' && l.ch != '\t' {
				prev, before = l.ch, prev
			}
		}

		t = l.stringToken(str.String())
	case '\\':
		if l.peek() != '\\' {
			t = l.token(TOKEN_ILLEGAL, "\\")
			break
		}
		t = l.lineString()
	case '`':
		var str strings.Builder
		l.marks = l.marks[:0]
		for {
			l.advance()

			if l.ch == EOF {
				return l.token(TOKEN_ILLEGAL, "unterminated string")
			}

			if l.ch == '\\' && l.peek() == '`' {
				l.mark(&str, '`')
				l.advance()
				continue
			}

			if l.ch == '\\' {
				l.mark(&str, '\\')
				l.mark(&str, '\\')
				continue
			}

			if l.ch == '`' {
				break
			}

			l.mark(&str, l.ch)
		}

		t = l.stringToken(str.String())
	case '\'':
		l.advance()

		if l.ch == EOF || l.ch == '\'' {
			return l.token(TOKEN_ILLEGAL, "empty char literal")
		}

		value := rune(l.ch)
		switch {
		case l.ch == '\\':
			escaped, ok := l.charEscape()
			if !ok {
				return l.token(TOKEN_ILLEGAL, "unknown escape sequence in char literal")
			}
			value = escaped
		case l.ch >= 0x80:
			decoded, size := utf8.DecodeRune(l.buf[l.pos:])
			if decoded == utf8.RuneError && size <= 1 {
				return l.token(TOKEN_ILLEGAL, "a char literal must be valid UTF-8")
			}
			for range size - 1 {
				l.advance()
			}
			value = decoded
		}

		if l.peek() != '\'' {
			return l.token(TOKEN_ILLEGAL, "a char literal holds one character: use a string for several")
		}

		l.advance()
		t = l.token(TOKEN_CHAR_LITERAL, string(value))

	default:
		var builder strings.Builder
		if isAlpha(l.ch) {
			builder.WriteByte(l.ch)
			for isAlphaNumeric(l.peek()) {
				builder.WriteByte(l.advance())
			}
			str := builder.String()

			if str == "c" && (l.peek() == '"' || l.peek() == '`') {
				col := l.tokenCol
				l.advance()
				quoted := l.NextToken()
				quoted.Column = col
				quoted.CString = true
				return quoted
			}

			tType, ok := keywords[str]
			if ok {
				t = l.token(tType, str)
			} else {
				t = l.token(TOKEN_IDENT, str)
			}
		} else if isNumeric(l.ch) {
			if l.ch == '0' {
				switch l.peek() {
				case 'x', 'X':
					return l.parseNumberBases(&builder, "0123456789abcdef")
				case 'o', 'O':
					return l.parseNumberBases(&builder, "01234567")
				case 'b', 'B':
					return l.parseNumberBases(&builder, "01")
				}
			}

			builder.WriteByte(l.ch)
			for isNumeric(l.peek()) || l.peek() == '_' {
				c := l.advance()
				if c == '_' {
					continue
				}
				builder.WriteByte(c)
			}

			if l.peek() == '.' && isNumeric(l.peekNext()) {
				builder.WriteByte(l.advance())
				for isNumeric(l.peek()) || l.peek() == '_' {
					c := l.advance()
					if c == '_' {
						continue
					}
					builder.WriteByte(c)
				}
				l.exponent(&builder)
				t = l.token(TOKEN_FLOAT_LITERAL, builder.String())
				l.advance()
				return t
			}
			if l.peek() == '.' && l.peekNext() != '.' && !isAlpha(l.peekNext()) {
				l.advance()
				return l.token(TOKEN_ILLEGAL, "invalid float definition")
			}
			if l.exponent(&builder) {
				t = l.token(TOKEN_FLOAT_LITERAL, builder.String())
				l.advance()
				return t
			}
			t = l.token(TOKEN_INT_LITERAL, builder.String())
		} else {
			t = l.token(TOKEN_ILLEGAL, string(l.ch))
		}
	}

	l.advance()
	return t
}

func (l *Lexer) exponent(b *strings.Builder) bool {
	if l.peek() != 'e' && l.peek() != 'E' {
		return false
	}

	digit := l.peekNext()
	if digit == '+' || digit == '-' {
		digit = l.read(l.pos + 3)
	}
	if !isNumeric(digit) {
		return false
	}

	b.WriteByte(l.advance())
	if l.peek() == '+' || l.peek() == '-' {
		b.WriteByte(l.advance())
	}
	for isNumeric(l.peek()) || l.peek() == '_' {
		c := l.advance()
		if c == '_' {
			continue
		}
		b.WriteByte(c)
	}
	return true
}

func (l *Lexer) lineString() Token {
	var str strings.Builder
	l.marks = l.marks[:0]
	l.advance()
	for {
		for l.peek() != '\n' && l.peek() != EOF {
			l.advance()
			switch l.ch {
			case '\r':
			case '\\':
				l.mark(&str, '\\')
				l.mark(&str, '\\')
			default:
				l.mark(&str, l.ch)
			}
		}

		next := l.pos + 1
		for next < len(l.buf) && isSpace(l.buf[next]) {
			next++
		}
		if next+1 >= len(l.buf) || l.buf[next] != '\\' || l.buf[next+1] != '\\' {
			break
		}
		for l.pos < next+1 {
			l.advance()
		}
		l.mark(&str, '\n')
	}
	return l.stringToken(str.String())
}

func opensNested(prev, before byte) bool {
	if prev == 'c' {
		return before == 0 || !isAlphaNumeric(before)
	}
	return prev != 0 && strings.IndexByte("(,=+-*/[:!<>&|?", prev) >= 0
}

func (l *Lexer) nestedEnds() bool {
	for pos := l.pos + 1; ; pos++ {
		switch l.read(pos) {
		case EOF, '\n', '\r':
			return false
		case '\\':
			pos++
		case '"':
			return true
		}
	}
}

func (l *Lexer) mark(str *strings.Builder, b byte) {
	str.WriteByte(b)
	l.marks = append(l.marks, Point{Line: l.line, Col: l.column})
}

func (l *Lexer) stringToken(value string) Token {
	t := l.token(TOKEN_STRING_LITERAL, value)
	if len(l.marks) == len(value) && strings.IndexByte(value, '{') >= 0 {
		t.Map = append([]Point(nil), l.marks...)
	}
	return t
}

func (l *Lexer) token(t TokenType, lit string) Token {
	l.lastTokenEnd = l.line
	return Token{Type: t, Literal: lit, Line: l.tokenLine, Column: l.tokenCol, EndLine: l.line, EndColumn: l.column}
}

func (l *Lexer) read(pos int) byte {
	if pos >= len(l.buf) {
		return EOF
	}

	return l.buf[pos]
}

func (l *Lexer) advance() byte {
	l.pos++
	l.ch = l.read(l.pos)
	l.count()

	return l.ch
}

func (l *Lexer) count() {
	switch {
	case l.ch == '\n':
		l.line++
		l.column = 0
	case l.ch&0xC0 == 0x80:
	case l.ch >= 0xF0:
		l.column += 2
	default:
		l.column++
	}
}

func (l *Lexer) peek() byte {
	return l.read(l.pos + 1)
}

func (l *Lexer) peekNext() byte {
	return l.read(l.pos + 2)
}

func (l *Lexer) parseNumberBases(b *strings.Builder, charset string) Token {
	b.WriteByte(l.ch)
	b.WriteByte(l.advance())
	for strings.IndexByte(charset, lowerByte(l.peek())) != -1 || l.peek() == '_' {
		if l.peek() == '_' {
			l.advance()
			continue
		}
		b.WriteByte(l.advance())
	}

	t := l.token(TOKEN_INT_LITERAL, b.String())
	l.advance()
	return t
}

func lowerByte(ch byte) byte {
	if ch >= 'A' && ch <= 'Z' {
		return ch + ('a' - 'A')
	}
	return ch
}

func isEndLine(ch byte) bool {
	return ch == '\r' || ch == '\n'
}

func isSpace(ch byte) bool {
	switch ch {
	case ' ', '\t', '\n', '\r':
		return true
	default:
		return false
	}
}

func isAlpha(ch byte) bool {
	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_'
}

func isNumeric(ch byte) bool {
	return ch >= 48 && ch <= 57
}

func isAlphaNumeric(ch byte) bool {
	return isAlpha(ch) || isNumeric(ch)
}

func (l *Lexer) charEscape() (rune, bool) {
	switch c := l.advance(); c {
	case 'n':
		return '\n', true
	case 'r':
		return '\r', true
	case 't':
		return '\t', true
	case 'b':
		return '\b', true
	case 'f':
		return '\f', true
	case 'v':
		return '\v', true
	case 'a':
		return '\a', true
	case '\\', '\'', '"':
		return rune(c), true
	case '0':
		return 0, true
	case 'x':
		high, ok1 := hexDigit(l.advance())
		low, ok2 := hexDigit(l.advance())
		return rune(high<<4 | low), ok1 && ok2
	case 'u':
		if l.advance() != '{' {
			return 0, false
		}
		var value rune
		digits := 0
		for l.peek() != '}' {
			digit, ok := hexDigit(l.advance())
			if !ok || digits == 6 {
				return 0, false
			}
			value = value<<4 | rune(digit)
			digits++
		}
		l.advance()
		if digits == 0 || value > utf8.MaxRune || (value >= 0xD800 && value <= 0xDFFF) {
			return 0, false
		}
		return value, true
	}
	return 0, false
}

func hexDigit(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

func (l *Lexer) overflowOperator(plain, assign TokenType, first byte) Token {
	l.advance()
	mark := l.ch
	text := string([]byte{first, mark})
	if l.peek() == '=' {
		l.advance()
		return l.token(assign, text+"=")
	}
	return l.token(plain, text)
}
