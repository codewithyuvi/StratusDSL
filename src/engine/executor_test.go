package engine

import (
	"stratusdsl/src/ast"
	"stratusdsl/src/lexer"
	"strings"
	"testing"
)

func TestExecutionSuccess(t *testing.T) {
	// A mock AST that mimics:
	// RESOURCE server my_web {}
	// RESOURCE database my_db { attach_to: "my_web" }

	program := &ast.Program{
		Statements: []ast.Statement{
			&ast.ResourceStatement{
				Token: lexer.Token{Type: lexer.RESOURCE, Literal: "RESOURCE"},
				Type:  "server",
				Name:  "my_web",
			},
			&ast.ResourceStatement{
				Token: lexer.Token{Type: lexer.RESOURCE, Literal: "RESOURCE"},
				Type:  "database",
				Name:  "my_db",
				Properties: map[string]string{
					"attach_to": "my_web",
				},
			},
		},
	}

	outputs, err := Execute(program)
	if err != nil {
		t.Fatalf("Execute() returned unexpected error: %v", err)
	}

	if len(outputs) != 2 {
		t.Fatalf("Execute() returned %d outputs, expected 2", len(outputs))
	}

	if !strings.Contains(outputs[0], `"name":"my_web"`) {
		t.Errorf("First output doesn't contain correct name. got=%q", outputs[0])
	}
	if !strings.Contains(outputs[1], `"name":"my_db"`) {
		t.Errorf("Second output doesn't contain correct name. got=%q", outputs[1])
	}
}

func TestSemanticValidationError(t *testing.T) {
	// A mock AST that attempts to attach a DB to a non-existent server
	program := &ast.Program{
		Statements: []ast.Statement{
			&ast.ResourceStatement{
				Token: lexer.Token{Type: lexer.RESOURCE, Literal: "RESOURCE"},
				Type:  "database",
				Name:  "my_db",
				Properties: map[string]string{
					"attach_to": "ghost_server",
				},
			},
		},
	}

	_, err := Execute(program)
	if err == nil {
		t.Fatalf("Execute() did not return an error for invalid dependency")
	}

	expectedErr := "semantic error: resource 'my_db' attempts to attach to non-existent resource 'ghost_server'"
	if err.Error() != expectedErr {
		t.Errorf("Execute() error wrong. expected=%q, got=%q", expectedErr, err.Error())
	}
}
