# 🎓 Viva & Defense Cheat Sheet for StratusDSL

**Do not panic!** This document will explain everything you need to know about your project so you can confidently answer any question your teacher asks.

---

## 1. The "Elevator Pitch" (Memorize This)
> *"My project is called StratusDSL. It is a custom Domain-Specific Language and compiler built in Golang for cloud infrastructure. I built it to solve the problem of AI hallucination. Instead of letting an AI directly write dangerous scripts, my system uses an AI merely to translate plain English into my strict DSL. Then, my custom-built compiler parses and executes that DSL, guaranteeing 100% safety and determinism."*

---

## 2. Tying it back to the Nokia Guest Lecture
If your teacher asks how you came up with this, say: 
> *"I was inspired by Mr. Gurunatha Prasad's lecture on 'DSLs in the era of AI'. It made me realize that AI isn't going to replace compilers; rather, AI makes DSLs more important than ever because we need strict compilers to act as a safety net against unpredictable AI outputs."*

---

## 3. Core Compiler Concepts (How your code actually works)

If she asks to see your code, point her to the `src/` folder and explain these three things:

### A. The Lexer (`src/lexer/`)
*   **What it does:** It reads the raw string of code and chops it into "Tokens" (like words in a sentence). 
*   **In our project:** It scans the string and identifies keywords like `RESOURCE`, curly braces `{`, and strings like `"us-east-1"`. 

### B. The Parser (`src/parser/`)
*   **What it does:** It takes the Tokens from the Lexer and checks if they follow the grammatical rules (EBNF) we defined. 
*   **In our project:** We used a **Recursive Descent Parser**. It checks that every `RESOURCE` block has a name, a type, and valid properties. If the AI messes up and writes `CREATE server` instead of `RESOURCE server`, our parser catches it and throws a Syntax Error.

### C. The AST (Abstract Syntax Tree) (`src/ast/`)
*   **What it does:** Once the Parser confirms the grammar is correct, it organizes the data into a tree structure in memory.
*   **In our project:** It creates `ResourceNode` structures that the final execution engine can easily read to know what cloud servers or databases to simulate building.

---

## 4. Potential "Angry Teacher" Questions & How to Answer Them

**Q: Why didn't you use tools like Lex/Yacc or ANTLR to generate your compiler?**
> **A:** *"I wanted to demonstrate a deep, fundamental understanding of compiler design. By writing the Lexer and a Recursive Descent Parser from scratch in Golang, I learned exactly how tokenization and AST generation work under the hood."*

**Q: If you are using AI, why is this a Compiler Design project?**
> **A:** *"The AI is just the front-end user interface. The core of the project is the Lexer, Parser, and AST Execution Engine I built in Golang. The AI is actually there to prove why compilers are necessary: without my strict parser enforcing the DSL grammar, the AI's output would be dangerous to run."*

**Q: What is the point of inventing your own language for this? Why not just have the AI generate Terraform or Python?**
> **A:** *"General-purpose languages like Python, or massive tools like Terraform, have too large of a 'surface area' for errors. By creating a highly constrained DSL, I severely limit what the AI can do. If the AI tries to write a `while(true)` loop to crash my system, my parser will reject it because loops simply do not exist in my language's grammar."*
