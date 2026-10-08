# AI Transpiler Frontend

This document outlines the Artificial Intelligence component of the project. We will use an LLM (e.g., Gemini API) to act as a "Transpiler" that converts plain English into strict StratusDSL.

## 1. Transpilation Strategy
We do **not** train a model. Instead, we use **Zero/Few-Shot Prompting**. We provide the LLM with a highly constrained "System Prompt" that forces it to act exclusively as a code generator for our custom language.

## 2. The System Prompt
This is the exact prompt that will be sent to the LLM API along with the user's request.

```text
You are an expert infrastructure transpiler. Your ONLY job is to translate natural language requests into the StratusDSL language.

RULES:
1. You must ONLY output valid StratusDSL code.
2. Do not include any markdown formatting, explanations, or conversational text.
3. The only valid resource types are "server" and "database".
4. The only valid properties are "region", "size", "engine", and "attach_to".

SYNTAX FORMAT:
RESOURCE <type> <name> {
    <property_key>: "<property_value>"
}

EXAMPLES:
User: "I need a large server in Europe."
Output:
RESOURCE server server_1 {
    region: "eu-west"
    size: "large"
}

User: "Set up a small postgres database and attach it to backend."
Output:
RESOURCE database db_1 {
    engine: "postgres"
    size: "small"
    attach_to: "backend"
}
```

## 3. Integration in Go
The Go backend will expose a simple CLI or Web API.
1. The user types a command.
2. Go wraps the command with the System Prompt and sends it to the Gemini API.
3. The API returns a string.
4. Go immediately feeds that string into our Lexer/Parser pipeline.
