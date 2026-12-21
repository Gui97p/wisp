package lexer

//go:generate stringer -type=TokenType
type TokenType int

const (
	// Special
	TOKEN_ILLEGAL TokenType = iota
	TOKEN_EOF

	// Literals
	TOKEN_IDENT
	TOKEN_INT_LITERAL
	TOKEN_FLOAT_LITERAL
	TOKEN_STRING_LITERAL
	TOKEN_CHAR_LITERAL

	// Types
	TOKEN_INT
	TOKEN_UINT
	TOKEN_INT8
	TOKEN_UINT8
	TOKEN_INT16
	TOKEN_UINT16
	TOKEN_INT32
	TOKEN_UINT32
	TOKEN_INT64
	TOKEN_UINT64

	TOKEN_FLOAT
	TOKEN_FLOAT32
	TOKEN_FLOAT64

	TOKEN_BOOL
	TOKEN_BYTE
	TOKEN_CHAR
	TOKEN_STRING
	TOKEN_NULL

	// Keywords
	TOKEN_LET
	TOKEN_CONST
	TOKEN_FUNC
	TOKEN_EXTERN
	TOKEN_STRUCT
	TOKEN_TYPE
	TOKEN_ENUM
	TOKEN_MATCH
	TOKEN_EACH

	TOKEN_IF
	TOKEN_ELSE

	TOKEN_FOR
	TOKEN_IN
	TOKEN_LOOP
	TOKEN_UNTIL

	TOKEN_RETURN
	TOKEN_BREAK
	TOKEN_CONTINUE

	TOKEN_IMPORT
	TOKEN_PUBLIC
	TOKEN_INTERNAL
	TOKEN_PRIVATE
	TOKEN_AS
	TOKEN_NATIVE

	TOKEN_TRUE
	TOKEN_FALSE

	// Operators
	TOKEN_ASSIGN      // =
	TOKEN_PLUS        // +
	TOKEN_MINUS       // -
	TOKEN_STAR        // *
	TOKEN_SLASH       // /
	TOKEN_PERCENT     // %
	TOKEN_AMP         // &
	TOKEN_PIPE        // |
	TOKEN_XOR         // ^
	TOKEN_NXOR        // ~
	TOKEN_SHIFT_LEFT  // <<
	TOKEN_SHIFT_RIGHT // >>

	TOKEN_PLUS_ASSIGN        // +=
	TOKEN_MINUS_ASSIGN       // -=
	TOKEN_STAR_ASSIGN        // *=
	TOKEN_SLASH_ASSIGN       // /=
	TOKEN_PERCENT_ASSIGN     // %=
	TOKEN_AMP_ASSIGN         // &=
	TOKEN_PIPE_ASSIGN        // |=
	TOKEN_XOR_ASSIGN         // ^=
	TOKEN_SHIFT_LEFT_ASSIGN  // <<=
	TOKEN_SHIFT_RIGHT_ASSIGN // >>=

	TOKEN_INCREMENT // ++
	TOKEN_DECREMENT // --

	TOKEN_EQUAL     // ==
	TOKEN_NOT_EQUAL // !=

	TOKEN_LT  // <
	TOKEN_LTE // <=
	TOKEN_GT  // >
	TOKEN_GTE // >=

	TOKEN_AND // &&
	TOKEN_OR  // ||
	TOKEN_NOT // !

	TOKEN_ARROW // =>

	// Delimiters
	TOKEN_COMMA         // ,
	TOKEN_SEMICOLON     // ;
	TOKEN_COLON         // :
	TOKEN_QUESTION_MARK // ?
	TOKEN_COALESCE      // ??

	TOKEN_DOT          // .
	TOKEN_DOT_QUESTION // .?
	TOKEN_RANGE        // ..=
	TOKEN_RANGE_OPEN   // ..
	TOKEN_VARIADIC     // ...

	TOKEN_LPAREN // (
	TOKEN_RPAREN // )

	TOKEN_LBRACE // {
	TOKEN_RBRACE // }

	TOKEN_LBRACKET // [
	TOKEN_RBRACKET // ]

	TOKEN_AT // @

	TOKEN_DEFER
	TOKEN_YIELD
	TOKEN_INLINE
	TOKEN_HASH // #
	TOKEN_VAR
	TOKEN_STATIC
	TOKEN_INTERFACE
	TOKEN_IMPLEMENTS
	TOKEN_FAIL
	TOKEN_NOT_IN
)

var keywords = map[string]TokenType{
	"let":        TOKEN_LET,
	"const":      TOKEN_CONST,
	"func":       TOKEN_FUNC,
	"extern":     TOKEN_EXTERN,
	"var":        TOKEN_VAR,
	"struct":     TOKEN_STRUCT,
	"type":       TOKEN_TYPE,
	"enum":       TOKEN_ENUM,
	"match":      TOKEN_MATCH,
	"each":       TOKEN_EACH,
	"if":         TOKEN_IF,
	"else":       TOKEN_ELSE,
	"for":        TOKEN_FOR,
	"in":         TOKEN_IN,
	"loop":       TOKEN_LOOP,
	"until":      TOKEN_UNTIL,
	"return":     TOKEN_RETURN,
	"break":      TOKEN_BREAK,
	"continue":   TOKEN_CONTINUE,
	"import":     TOKEN_IMPORT,
	"public":     TOKEN_PUBLIC,
	"internal":   TOKEN_INTERNAL,
	"private":    TOKEN_PRIVATE,
	"as":         TOKEN_AS,
	"native":     TOKEN_NATIVE,
	"defer":      TOKEN_DEFER,
	"yield":      TOKEN_YIELD,
	"inline":     TOKEN_INLINE,
	"static":     TOKEN_STATIC,
	"interface":  TOKEN_INTERFACE,
	"implements": TOKEN_IMPLEMENTS,
	"fail":       TOKEN_FAIL,

	"int":    TOKEN_INT,
	"uint":   TOKEN_UINT,
	"int8":   TOKEN_INT8,
	"uint8":  TOKEN_UINT8,
	"int16":  TOKEN_INT16,
	"uint16": TOKEN_UINT16,
	"int32":  TOKEN_INT32,
	"uint32": TOKEN_UINT32,
	"int64":  TOKEN_INT64,
	"uint64": TOKEN_UINT64,

	"float":   TOKEN_FLOAT,
	"float32": TOKEN_FLOAT32,
	"float64": TOKEN_FLOAT64,
	"bool":    TOKEN_BOOL,
	"byte":    TOKEN_BYTE,
	"char":    TOKEN_CHAR,
	"string":  TOKEN_STRING,
	"null":    TOKEN_NULL,

	"true":  TOKEN_TRUE,
	"false": TOKEN_FALSE,
}

type Point struct {
	Line, Col int
}

type Token struct {
	Type      TokenType
	Literal   string
	Line      int
	Column    int
	EndLine   int
	EndColumn int

	Map []Point

	CString bool
}
