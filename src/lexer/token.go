package lexer

type TokenType string

type Token struct {
	Type    TokenType
	Literal string
}

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"

	// Identifiers + literals
	IDENT  = "IDENT" // add, foobar, x, y, ...
	STRING = "STRING"

	// Delimiters
	COLON  = ":"
	LBRACE = "{"
	RBRACE = "}"

	// Keywords
	RESOURCE = "RESOURCE"
)

var keywords = map[string]TokenType{
	"RESOURCE": RESOURCE,
}

func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return IDENT
}
