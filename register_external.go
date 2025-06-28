package gomcp

import "go-mcp/meta"

type ToolToRegister []*meta.FunctionMeta

func RegisterTools(tools ToolToRegister) {
	for _, tool := range tools {
		tool.Register()
	}
}
