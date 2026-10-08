package parser

import (
	"stratusdsl/src/ast"
	"stratusdsl/src/lexer"
	"testing"
)

func TestResourceStatement(t *testing.T) {
	input := `
RESOURCE server my_web_app {
    region: "us-east-1"
    size: "medium"
}
`
	l := lexer.New(input)
	p := New(l)

	program := p.ParseProgram()
	checkParserErrors(t, p)

	if program == nil {
		t.Fatalf("ParseProgram() returned nil")
	}
	if len(program.Statements) != 1 {
		t.Fatalf("program.Statements does not contain 1 statement. got=%d", len(program.Statements))
	}

	stmt := program.Statements[0]
	rs, ok := stmt.(*ast.ResourceStatement)
	if !ok {
		t.Fatalf("stmt is not *ast.ResourceStatement. got=%T", stmt)
	}

	if rs.Type != "server" {
		t.Errorf("rs.Type not 'server'. got=%s", rs.Type)
	}

	if rs.Name != "my_web_app" {
		t.Errorf("rs.Name not 'my_web_app'. got=%s", rs.Name)
	}

	if len(rs.Properties) != 2 {
		t.Fatalf("rs.Properties does not contain 2 properties. got=%d", len(rs.Properties))
	}

	if val, ok := rs.Properties["region"]; !ok || val != "us-east-1" {
		t.Errorf("rs.Properties['region'] wrong. got=%q", val)
	}

	if val, ok := rs.Properties["size"]; !ok || val != "medium" {
		t.Errorf("rs.Properties['size'] wrong. got=%q", val)
	}
}

func checkParserErrors(t *testing.T, p *Parser) {
	errors := p.Errors()
	if len(errors) == 0 {
		return
	}
	t.Errorf("parser has %d errors", len(errors))
	for _, msg := range errors {
		t.Errorf("parser error: %q", msg)
	}
	t.FailNow()
}
