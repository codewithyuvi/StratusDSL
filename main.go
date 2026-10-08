package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"stratusdsl/src/engine"
	"stratusdsl/src/lexer"
	"stratusdsl/src/parser"
	"stratusdsl/src/transpiler"
)

func main() {
	// If the user passes a file argument, run in File Mode
	if len(os.Args) > 1 {
		filename := os.Args[1]
		
		if !strings.HasSuffix(filename, ".stratus") {
			fmt.Println("❌ Error: StratusDSL files must have a .stratus extension")
			os.Exit(1)
		}
		
		runFile(filename)
		return
	}

	// Otherwise, run in Interactive AI Mode
	runInteractiveCLI()
}

// runFile reads a .stratus file and compiles it directly (No AI involved)
func runFile(filename string) {
	fmt.Printf("☁️  StratusDSL Compiler ☁️\n")
	fmt.Printf("---------------------------\n")
	fmt.Printf("Compiling file: %s\n\n", filename)

	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Printf("❌ Error reading file: %v\n", err)
		os.Exit(1)
	}

	dslCode := string(content)

	l := lexer.New(dslCode)
	p := parser.New(l)
	
	program := p.ParseProgram()
	
	if len(p.Errors()) != 0 {
		fmt.Println("❌ Compilation Failed! Syntax Errors:")
		for _, msg := range p.Errors() {
			fmt.Printf("\t- %s\n", msg)
		}
		os.Exit(1)
	}

	fmt.Println("[SYSTEM]: Compilation Successful. AST generated. Executing simulation...")
	outputs, err := engine.Execute(program)
	if err != nil {
		fmt.Printf("❌ Execution Failed! Semantic Error:\n\t- %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n✅ [EXECUTION SUCCESS]: Simulated Cloud Output:")
	for _, out := range outputs {
		fmt.Println(out)
	}
}

// runInteractiveCLI runs the prompt loop with the AI Transpiler
func runInteractiveCLI() {
	fmt.Println("☁️  Welcome to StratusDSL Interactive CLI ☁️")
	fmt.Println("-------------------------------------------")

	// Securely load the API key from the environment
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Println("[WARNING]: GEMINI_API_KEY environment variable not found. Falling back to 'mock' mode.")
		apiKey = "mock"
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\nEnter your infrastructure request (or type 'exit'):\n> ")
		if !scanner.Scan() {
			break
		}
		
		englishInput := strings.TrimSpace(scanner.Text())
		if englishInput == "" {
			continue
		}
		if strings.ToLower(englishInput) == "exit" {
			fmt.Println("Goodbye! 👋")
			break
		}

		fmt.Println("\n[SYSTEM]: Transpiling to StratusDSL via AI...")
		
		dslCode, err := transpiler.Transpile(englishInput, apiKey)
		if err != nil {
			fmt.Printf("❌ Transpiler Error: %v\n", err)
			continue
		}
		
		fmt.Printf("[GENERATED DSL]:\n%s\n\n", dslCode)

		fmt.Println("[SYSTEM]: Compiling StratusDSL (Lexing & Parsing)...")
		l := lexer.New(dslCode)
		p := parser.New(l)
		
		program := p.ParseProgram()
		
		if len(p.Errors()) != 0 {
			fmt.Println("❌ Compilation Failed! The AI hallucinated invalid syntax:")
			for _, msg := range p.Errors() {
				fmt.Printf("\t- %s\n", msg)
			}
			continue
		}

		fmt.Println("[SYSTEM]: Compilation Successful. AST generated. Executing simulation...")
		outputs, err := engine.Execute(program)
		if err != nil {
			fmt.Printf("❌ Execution Failed! Semantic Error:\n\t- %v\n", err)
			continue
		}

		fmt.Println("\n✅ [EXECUTION SUCCESS]: Simulated Cloud Output:")
		for _, out := range outputs {
			fmt.Println(out)
		}
	}
}
