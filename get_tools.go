package gomcp

import (
	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

func IsRegistered(toolName string) bool {
	_, err := tools.GetMCPTool(toolName)
	return err == nil //nolint:wrapcheck //
}

func GetMCPTools() []*types.Tool {
	return tools.GetMCPTools() //nolint:wrapcheck //
}

func GetTool(toolName string) (types.ToolFunc, error) {
	return tools.GetMCPTool(toolName) //nolint:wrapcheck //
}
