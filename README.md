# ☁️ StratusDSL

> **Bridging the gap between Natural Language AI and Deterministic Infrastructure Execution.**

StratusDSL is a custom Domain-Specific Language (DSL) and a complete compiler backend built entirely in **Golang**. It features an AI-driven frontend that allows users to provision complex cloud infrastructure (like servers and databases) using plain English, without the risk of AI hallucination.

## 🚀 The Problem it Solves
In the modern era of Generative AI, developers want to use Natural Language to manage their infrastructure. However, giving an LLM direct access to cloud APIs or Terraform scripts is dangerous. AI models hallucinate—they might accidentally delete a production database or provision resources incorrectly.

**StratusDSL solves this by decoupling intent from execution.**

## 🧠 How It Works (The Architecture)

1. **The AI Frontend (Transpiler):** The user types plain English. An LLM (via API) acts purely as a translator, outputting strict `StratusDSL` code using zero/few-shot prompting.
2. **The Golang Compiler:** 
   * **Lexer:** Tokenizes the raw DSL string.
   * **Parser:** A strict Recursive Descent Parser verifies the grammar. If the AI hallucinated invalid syntax, the parser safely rejects it.
   * **AST:** Builds an Abstract Syntax Tree of the infrastructure plan.
3. **The Execution Engine:** Walks the AST, performs semantic validation (e.g., ensuring a database attaches to a valid server), and deterministically simulates the cloud provisioning.

## 💻 Example Workflow

**User Input (Natural Language):**
> "Set up a medium web server in New York and attach a postgres database to it."

**AI Transpiler Output (StratusDSL):**
```text
RESOURCE server web_server {
    region: "us-east"
    size: "medium"
}

RESOURCE database main_db {
    engine: "postgres"
    attach_to: "web_server"
}
```

**Golang Execution Engine Output (Simulated):**
```json
{"status":"SUCCESS","message":"Provisioned server","type":"server","name":"web_server","config":{"region":"us-east","size":"medium"}}
{"status":"SUCCESS","message":"Provisioned database","type":"database","name":"main_db","config":{"attach_to":"web_server","engine":"postgres"}}
```

## 🛠️ Project Structure
* `docs/`: Comprehensive architectural specifications and grammar rules.
* `src/lexer/`: Go implementation of the tokenizer.
* `src/ast/`: Abstract Syntax Tree node definitions.
* `src/parser/`: Recursive Descent parser for grammar enforcement.
* `src/engine/`: AST walker and semantic validator.

## 📚 Technical Highlights
* Built 100% in Golang (no external parser generators like Yacc/Bison used).
* 100% Test-Driven Development (TDD) coverage for Lexer, Parser, and Engine.
* Demonstrates advanced systems engineering (Compiler Design) integrated with modern AI (Prompt Engineering).
