# StratusDSL: Grammar and Language Specification

This document defines the strict vocabulary and syntax for StratusDSL. Our compiler will enforce these rules with zero tolerance for deviations, ensuring the AI cannot hallucinate invalid commands.

## 1. Core Concepts
StratusDSL focuses on declaring infrastructure **Resources**. 
A resource has a `Type`, a unique `Identifier`, and a block of `Properties`.

## 2. Supported Resource Types
*   `server`: A compute instance.
*   `database`: A managed database instance.

## 3. Syntax Example
```text
RESOURCE server my_web_app {
    region: "us-east-1"
    size: "medium"
}

RESOURCE database my_db {
    engine: "postgres"
    attach_to: "my_web_app"
}
```

## 4. EBNF (Extended Backus-Naur Form) Grammar
This is the formal grammar our Golang Parser will implement.

```ebnf
Program         ::= Statement*
Statement       ::= ResourceDecl

ResourceDecl    ::= "RESOURCE" ResourceType Identifier "{" PropertyList "}"
ResourceType    ::= "server" | "database"
Identifier      ::= [a-zA-Z_][a-zA-Z0-9_]*

PropertyList    ::= Property*
Property        ::= PropertyKey ":" PropertyValue
PropertyKey     ::= "region" | "size" | "engine" | "attach_to"
PropertyValue   ::= StringLiteral

StringLiteral   ::= '"' [^"]* '"'
```

## 5. Lexical Rules
*   **Whitespace:** Spaces, tabs, and newlines are ignored (except within string literals).
*   **Case Sensitivity:** Keywords (`RESOURCE`) are case-sensitive. Resource types (`server`, `database`) are lowercase.
*   **Comments:** (Optional for future) lines starting with `#` are ignored.
