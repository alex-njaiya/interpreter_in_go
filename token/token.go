package token

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

// define the token types as constants

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	//IDENT (Identifiers + literals) -- add, fn, x, y
	IDENT = "IDENT"
	INT   = "INT"

	// operators
	PLUS   = "+"
	ASSIGN = "="

	// delimeters
	COMMA     = ","
	SEMICOLON = ";"

	LEFT_PAREN  = "("
	RIGHT_PAREN = ")"
	LEFT_BRACE  = "{"
	RIGHT_BRACE = "}"

	// keywords
	FUNCTION = "FUNCTION"
	LET      = "LET"
)
