package mcp

import (
	"encoding/json"
	"errors"
	"strings"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/prompts"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

var (
	ErrInvalidPromptsListParams = errors.New("invalid prompts/list params")
	ErrInvalidPromptsGetParams  = errors.New("invalid prompts/get params")
	ErrPromptNameRequired       = errors.New("prompt name is required")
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
func handlePromptsList(params json.RawMessage) (json.RawMessage, error) {
	var listParams types.PromptsListParams
	if len(params) > 0 {
		err := json.Unmarshal(params, &listParams)
		if err != nil {
			return nil, errors.Join(ErrInvalidPromptsListParams, err)
		}
	}

	// Get prompts from registry
	registryPrompts := prompts.GetMCPPrompts()

	// Create proper PromptsListResult and marshal to json.RawMessage
	result := &types.PromptsListResult{
		Prompts:    registryPrompts,
		NextCursor: nil, // No pagination for now
	}

	bytes, err := json.Marshal(result)
	if err != nil {
		return nil, errors.New("failed to marshal prompts list result Error: " + err.Error())
	}

	return json.RawMessage(bytes), nil
}

// handlePromptsGet handles the prompts/get request
func handlePromptsGet(params json.RawMessage) (json.RawMessage, error) {
	var getParams types.PromptsGetParams
	err := json.Unmarshal(params, &getParams)
	if err != nil {
		return nil, errors.Join(ErrInvalidPromptsGetParams, err)
	}

	if getParams.Name == "" {
		return nil, ErrPromptNameRequired
	}

	// Get the prompt handler from registry
	handler, err := prompts.GetMCPPrompt(getParams.Name)
	if err != nil {
		return nil, errors.New("prompt not found Error: " + err.Error())
	}

	// Execute the prompt handler - it should return the PromptsGetResult as json.RawMessage
	return handler(getParams.Arguments, "")
}
