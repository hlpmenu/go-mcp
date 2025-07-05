package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

func handlePrompts(params json.RawMessage, method string) (any, error) {
	method = strings.TrimPrefix(method, "prompts/")
	switch method {
	case "list":
		return handlePromptsList(params)
	case "get":
		return handlePromptsGet(params)
	default:
		return nil, errors.New("unknown prompts method requested: " + method)
	}
}

// handlePromptsList handles the prompts/list request
func handlePromptsList(params json.RawMessage) (*types.PromptsListResult, error) {
	var listParams types.PromptsListParams
	if len(params) > 0 {
		if err := json.Unmarshal(params, &listParams); err != nil {
			return nil, fmt.Errorf("invalid prompts/list params: %w", err)
		}
	}

	// TODO: Implement actual prompt retrieval from registry
	// For now, return empty list as this is just the architecture
	prompts := make([]types.Prompt, 0)

	return &types.PromptsListResult{
		Prompts:    prompts,
		NextCursor: nil, // No pagination for now
	}, nil
}

// handlePromptsGet handles the prompts/get request
func handlePromptsGet(params json.RawMessage) (*types.PromptsGetResult, error) {
	var getParams types.PromptsGetParams
	if err := json.Unmarshal(params, &getParams); err != nil {
		return nil, fmt.Errorf("invalid prompts/get params: %w", err)
	}

	// TODO: Implement actual prompt retrieval and processing
	// For now, return empty result as this is just the architecture
	if getParams.Name == "" {
		return nil, errors.New("prompt name is required")
	}

	// Placeholder implementation
	return &types.PromptsGetResult{
		Description: nil,
		Messages:    make([]types.PromptMessage, 0),
	}, nil
}
