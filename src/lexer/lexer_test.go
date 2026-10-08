package lexer

import (
	"testing"
)

func TestNextToken(t *testing.T) {
	input := `
RESOURCE server my_web_app {
    region: "us-east-1"
    size: "medium"
}
`

	tests := []struct {
		expectedType    TokenType
		expectedLiteral string
	}{
		{RESOURCE, "RESOURCE"},
		{IDENT, "server"},
		{IDENT, "my_web_app"},
		{LBRACE, "{"},
		{IDENT, "region"},
		{COLON, ":"},
		{STRING, "us-east-1"},
		{IDENT, "size"},
		{COLON, ":"},
		{STRING, "medium"},
		{RBRACE, "}"},
		{EOF, ""},
	}

	l := New(input)

	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}

		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
	}
}
