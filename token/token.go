package token


type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// identifiers and literals
	IDENT = "IDENT" // these are variable names such as foo, bar, x and y
	INT   = "INT"

	// operators
	ASSIGN = "="
	PLUS   = "+"
	MINUS = "-" 
	BANG = "!"
	ASTERIK = "*"
	SLASH = "/"

	LT = "<"
	GT = ">"

	// delimeters
	COMMA     = ","
	SEMICOLON = ";"

	LPAREN = "("
	RPAREN = ")"
	LBRACE = "{"
	RBRACE = "}"

	EQ = "=="
	NOT_EQ = "!="

	// keywords
	FUNCTION = "FUNCTION"
	LET      = "LET"
	IF = "IF"
	ELSE = "ELSE"
	TRUE = "TRUE"
	FALSE = "FALSE"
	RETURN = "RETURN"
)


var keywords = map[string]TokenType {
	"let": LET,
	"fn": FUNCTION,
	"if": IF,
	"else": ELSE,
	"true": TRUE,
	"false": FALSE,
	"return": RETURN,
}


func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}

	return IDENT
}

