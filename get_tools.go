package gomcp

import (
	"go-mcp/tools"
	"go-mcp/types"
)

func IsRegistered(toolName string) bool {
	_, err := tools.GetMCPTool(toolName)
	return err == nil
}

func GetMCPTools() []*types.Tool {
	return tools.GetMCPTools()
}

func GetTool(toolName string) (types.ToolFunc, error) {
	return tools.GetMCPTool(toolName)
}
