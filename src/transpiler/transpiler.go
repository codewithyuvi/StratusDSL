package transpiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Transpile sends the natural language input to the Gemini API and returns the generated DSL string.
// If apiKey is "mock", it returns a simulated successful response for testing.
func Transpile(userInput string, apiKey string) (string, error) {
	if apiKey == "mock" {
		return `RESOURCE server web_server {
    region: "us-east"
    size: "medium"
}

RESOURCE database main_db {
    engine: "postgres"
    attach_to: "web_server"
}`, nil
	}

	if apiKey == "" {
		return "", fmt.Errorf("API key is required")
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-1.5-flash:generateContent?key=%s", apiKey)

	systemPrompt := `You are an expert infrastructure transpiler. Your ONLY job is to translate natural language requests into the StratusDSL language.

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
}`

	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"role": "user",
				"parts": []map[string]interface{}{
					{"text": userInput},
				},
			},
		},
		"systemInstruction": map[string]interface{}{
			"parts": []map[string]interface{}{
				{"text": systemPrompt},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error: %s", string(body))
	}

	var response struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return "", err
	}

	if len(response.Candidates) > 0 && len(response.Candidates[0].Content.Parts) > 0 {
		text := response.Candidates[0].Content.Parts[0].Text
		// Clean up any potential markdown formatting the AI might sneak in
		text = strings.ReplaceAll(text, "```text", "")
		text = strings.ReplaceAll(text, "```", "")
		return strings.TrimSpace(text), nil
	}

	return "", fmt.Errorf("no content returned from API")
}
