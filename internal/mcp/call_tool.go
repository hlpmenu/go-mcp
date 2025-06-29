package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/env"
	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

var (
	ErrInvalidToolName  = errors.New("invalid tool name")
	ErrToolDoesNotExist = errors.New("tool does not exist")
)

func callTool(name string, args json.RawMessage) (*types.ToolsCallResult, error) {
	if name == "" {
		return nil, ErrInvalidToolName
	}

	tool, err := tools.GetMCPTool(name)
	if err != nil {
		return nil, err
	}
	result, err := tool(args, env.PWD)
	switch {
	case err != nil:
		return newErrorResult(fmt.Sprintf("tool execution failed: %v", err)), nil
	case len(result) == 0:
		return newErrorResult("tool executed successfully but returned an empty result"), nil
	default:
		return newSuccessResult(string(result)), nil
	}
}

// Helper functions for results
func newErrorResult(message string) *types.ToolsCallResult {
	return &types.ToolsCallResult{
		Content: []types.Content{
			{
				Type: "text",
				Text: message,
			},
		},
		IsError: true,
	}
}

func newSuccessResult(text string) *types.ToolsCallResult {
	return &types.ToolsCallResult{
		Content: []types.Content{
			{
				Type: "text",
				Text: text,
			},
		},
		IsError: false,
	}
}
