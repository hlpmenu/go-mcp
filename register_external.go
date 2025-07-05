package gomcp

import (
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/prompts"
	"gopkg.hlmpn.dev/pkg/go-mcp/meta"
	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
)

type ToolToRegister []*meta.FunctionMeta
type PromptToRegister []*meta.PromptMeta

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

// Prompts

func RegisterPrompts(mcpprompts PromptToRegister) {
	prompts.Reset()
	for _, prompt := range mcpprompts {
		prompt.Register()
	}
}
func AddPrompt(prompt *meta.PromptMeta) {
	prompt.Register()
}
func RemovePrompt(name string) {
	prompts.Remove(name)
}
