package main

import (
	"fmt"
	"os"
	"stratusdsl/src/engine"
	"stratusdsl/src/lexer"
	"stratusdsl/src/parser"
	"stratusdsl/src/transpiler"
)

func main() {
	fmt.Println("☁️  Welcome to StratusDSL Interactive CLI ☁️")
	fmt.Println("-------------------------------------------")

	// 1. Natural Language Input
	englishInput := "Set up a medium web server in New York and attach a postgres database to it."
	fmt.Printf("[USER INPUT]: %s\n\n", englishInput)

	// 2. Transpile via AI
	fmt.Println("[SYSTEM]: Transpiling to StratusDSL via AI...")
	
	// Securely load the API key from the environment
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Println("[WARNING]: GEMINI_API_KEY environment variable not found. Falling back to 'mock' mode.")
		apiKey = "mock"
	}

	dslCode, err := transpiler.Transpile(englishInput, apiKey)
	if err != nil {
		fmt.Printf("Transpiler Error: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Printf("[GENERATED DSL]:\n%s\n\n", dslCode)

	// 3. Compile (Lexer + Parser)
	fmt.Println("[SYSTEM]: Compiling StratusDSL (Lexing & Parsing)...")
	l := lexer.New(dslCode)
	p := parser.New(l)
	
	program := p.ParseProgram()
	
	if len(p.Errors()) != 0 {
		fmt.Println("❌ Compilation Failed! The AI hallucinated invalid syntax:")
		for _, msg := range p.Errors() {
			fmt.Printf("\t- %s\n", msg)
		}
		os.Exit(1)
	}

	// 4. Execution & Semantic Validation
	fmt.Println("[SYSTEM]: Compilation Successful. AST generated. Executing simulation...")
	outputs, err := engine.Execute(program)
	if err != nil {
		fmt.Printf("❌ Execution Failed! Semantic Error:\n\t- %v\n", err)
		os.Exit(1)
	}

	// 5. Output
	fmt.Println("\n✅ [EXECUTION SUCCESS]: Simulated Cloud Output:")
	for _, out := range outputs {
		fmt.Println(out)
	}
}
