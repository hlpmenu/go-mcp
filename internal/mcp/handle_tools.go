package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

func handleTools(params json.RawMessage, method string) (any, error) {
	method = strings.TrimPrefix(method, "tools/")
	switch method {
	case "list":
		return handleToolsList(params)
	case "call":
		return handleToolCall(params)
	default:
		return nil, errors.New("unknown tools method requested: " + method)
	}
}

func handleToolCall(params json.RawMessage) (*types.ToolsCallResult, error) {
	var callParams types.ToolsCallParams
	err := json.Unmarshal(params, &callParams)
	if err != nil {
		return nil, errors.Join(ErrInvalidToolCallParams, err)
	}

	return callTool(callParams.Name, callParams.Arguments)
}

// var cachedToolListJson []byte

func handleToolsList(params json.RawMessage) (types.ToolsListResult, error) {
	var listParams types.ToolsListParams
	if len(params) > 0 {
		if err := json.Unmarshal(params, &listParams); err != nil {
			return types.ToolsListResult{}, fmt.Errorf("invalid tools/list params: %w", err)
		}
	}

	// Get tools directly from registry
	toolsFromRegistry := tools.GetMCPTools()

	return types.ToolsListResult{
		Tools: toolsFromRegistry,
	}, nil
}
