package gomcp

import (
	"go-mcp/meta"
	"go-mcp/tools"
)

type ToolToRegister []*meta.FunctionMeta

func RegisterTools(mcptools ToolToRegister) {
	tools.Reset()
	for _, tool := range mcptools {
		tool.Register()
	}
}

func AddTool(tool *meta.FunctionMeta) {
	tool.Register()
}

func RemoveTool(name string) {
	tools.Remove(name)
}
