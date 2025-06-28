package mcp

import (
	"encoding/json"
	"fmt"
	"go-mcp/tools"
	"go-mcp/types"
)

var cachedToolListJson []byte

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
