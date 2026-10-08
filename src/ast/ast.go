package ast

import (
	"bytes"
	"fmt"
	"stratusdsl/src/lexer"
)

// The base Node interface
type Node interface {
	TokenLiteral() string
	String() string
}

// Statement is a marker interface for statement nodes (e.g., resources)
type Statement interface {
	Node
	statementNode()
}

// Program is the root node of every AST
type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	}
	return ""
}

func (p *Program) String() string {
	var out bytes.Buffer
	for _, s := range p.Statements {
		out.WriteString(s.String())
		out.WriteString("\n")
	}
	return out.String()
}

// ResourceStatement represents a "RESOURCE type name { ... }" block
type ResourceStatement struct {
	Token      lexer.Token // the 'RESOURCE' token
	Type       string      // e.g., 'server' or 'database'
	Name       string      // e.g., 'my_web_app'
	Properties map[string]string
}

func (rs *ResourceStatement) statementNode()       {}
func (rs *ResourceStatement) TokenLiteral() string { return rs.Token.Literal }
func (rs *ResourceStatement) String() string {
	var out bytes.Buffer

	out.WriteString("RESOURCE ")
	out.WriteString(rs.Type)
	out.WriteString(" ")
	out.WriteString(rs.Name)
	out.WriteString(" {\n")

	for key, val := range rs.Properties {
		out.WriteString(fmt.Sprintf("\t%s: \"%s\"\n", key, val))
	}

	out.WriteString("}")
	return out.String()
}
