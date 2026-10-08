# StratusDSL: Project Overview

## 1. Executive Summary
**StratusDSL** is a Domain-Specific Language (DSL) and compiler built in Golang, paired with an AI-driven Natural Language transpiler frontend. It is designed to safely and deterministically provision cloud infrastructure (like servers and databases) using plain English commands.

## 2. Problem Statement
In the era of Generative AI, there is a strong desire to use Large Language Models (LLMs) to write code and manage infrastructure. However, allowing an LLM to directly execute cloud API calls or write general-purpose scripts (like Python or Terraform) is highly risky due to **hallucinations**. An LLM might accidentally delete a production database or provision expensive servers unnecessarily.

## 3. The Solution
StratusDSL solves this by decoupling intent from execution:
1. **The AI Transpiler:** Uses a strict prompt to translate user English into our custom `StratusDSL`.
2. **The Golang Compiler:** Our custom-built backend reads the DSL, strictly parses it for safety and correctness, and builds an Abstract Syntax Tree (AST). If the AI hallucinates invalid syntax, the compiler throws a safe error and halts.
3. **The Execution Engine:** Only if the AST is 100% valid does the engine "execute" the infrastructure provisioning.

## 4. System Architecture Workflow

```mermaid
sequenceDiagram
    participant User
    participant AITranspiler as AI Transpiler (LLM)
    participant Lexer as Go Lexer
    participant Parser as Go Parser (AST)
    participant Engine as Execution Engine

    User->>AITranspiler: "Create a medium server in NY"
    Note over AITranspiler: Translates NL to StratusDSL
    AITranspiler->>Lexer: `RESOURCE server { region: "us-east" }`
    Lexer->>Parser: Stream of Tokens
    Note over Parser: Validates Grammar
    Parser->>Engine: Abstract Syntax Tree (AST)
    Note over Engine: Simulates Cloud API Calls
    Engine-->>User: "Success: Server Provisioned"
```
