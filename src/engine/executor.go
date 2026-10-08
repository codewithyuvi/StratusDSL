package engine

import (
	"encoding/json"
	"fmt"
	"stratusdsl/src/ast"
)

// ExecutionResult represents the simulated output of a resource creation
type ExecutionResult struct {
	Status  string            `json:"status"`
	Message string            `json:"message"`
	Type    string            `json:"type"`
	Name    string            `json:"name"`
	Config  map[string]string `json:"config,omitempty"`
}

// Execute walks the AST, validates dependencies, and simulates cloud provisioning
func Execute(program *ast.Program) ([]string, error) {
	var outputs []string
	// Keep track of what we've built for dependency validation
	createdResources := make(map[string]bool)

	for _, stmt := range program.Statements {
		rs, ok := stmt.(*ast.ResourceStatement)
		if !ok {
			continue
		}

		// Semantic Validation: Dependency check
		if attachTarget, exists := rs.Properties["attach_to"]; exists {
			if !createdResources[attachTarget] {
				return nil, fmt.Errorf("semantic error: resource '%s' attempts to attach to non-existent resource '%s'", rs.Name, attachTarget)
			}
		}

		// Simulation: Mark as created
		createdResources[rs.Name] = true

		res := ExecutionResult{
			Status:  "SUCCESS",
			Message: fmt.Sprintf("Provisioned %s", rs.Type),
			Type:    rs.Type,
			Name:    rs.Name,
			Config:  rs.Properties,
		}

		jsonBytes, err := json.Marshal(res)
		if err != nil {
			return nil, fmt.Errorf("failed to generate simulation output: %v", err)
		}

		outputs = append(outputs, string(jsonBytes))
	}

	return outputs, nil
}
