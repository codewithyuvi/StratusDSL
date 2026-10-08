# StratusDSL Workspace Context

This document serves as the central map and set of rules for any AI agent operating within the StratusDSL workspace. Before making any architectural changes or writing new code, you MUST reference the documentation mapped below.

## 1. Documentation Map (`docs/`)
The `docs/` directory contains the authoritative specification for this project.
*   **`docs/01_project_overview.md`**: High-level architecture and workflow. Read this to understand the end-to-end goal.
*   **`docs/02_dsl_grammar_spec.md`**: The strict EBNF grammar. If you are modifying the Parser or Lexer, this is your source of truth.
*   **`docs/03_compiler_architecture.md`**: The Golang design patterns for the Lexer, Parser, and AST. 
*   **`docs/04_ai_transpiler_prompting.md`**: Contains the exact prompt and few-shot examples used by the AI frontend.
*   **`docs/05_execution_simulation.md`**: Explains how the execution engine simulates cloud outputs.

## 2. Source Code Architecture (Proposed for `src/`)
When we begin writing the Golang code, it must follow this strict modular structure:

*   **`src/lexer/`**: Contains `lexer.go` and `token.go`. Responsible for converting the raw DSL string into tokens.
*   **`src/ast/`**: Contains `ast.go`. Defines the interfaces and structs for the Abstract Syntax Tree nodes.
*   **`src/parser/`**: Contains `parser.go`. Consumes tokens from the lexer and builds the AST based on the grammar spec.
*   **`src/engine/`**: Contains `executor.go`. Traverses the generated AST and simulates the output.
*   **`src/transpiler/`**: Contains the logic to call the LLM API (e.g., Gemini) with the System Prompt.
*   **`main.go`**: The entry point that ties the Transpiler, Lexer, Parser, and Engine together.

## 3. Core Rules for Agents
1.  **Zero Hallucination Tolerance:** The compiler must fail safely if invalid syntax is provided. Do not attempt to "guess" what the user meant inside the Go parser.
2.  **No Direct Cloud Calls:** This project simulates infrastructure. Do not import real AWS/GCP SDKs unless explicitly instructed by the user.
3.  **Strict Grammar Adherence:** The Go Parser must exactly match the EBNF defined in `02_dsl_grammar_spec.md`.
