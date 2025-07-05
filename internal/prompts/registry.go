package prompts

import (
	"fmt"
	"slices"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

type PromptHandlers map[string]types.PromptFunc
type mcpPromptDefinitions []*types.Prompt

var (
	mcpPromptDefs     = make(mcpPromptDefinitions, 0)
	mcpPromptHandlers = make(PromptHandlers)
)

// Global functions to expose internal vars
func GetMCPPrompt(name string) (types.PromptFunc, error) {
	handler, ok := mcpPromptHandlers[name]
	if !ok {
		return nil, fmt.Errorf("prompt %q not found", name)
	}
	return handler, nil
}

func GetMCPPrompts() []*types.Prompt {
	return mcpPromptDefs
}

// Add adds a new MCP prompt handler to the map
func AddHandler(name string, handler types.PromptFunc) {
	mcplog.Printf("Registering prompt %s", name)
	mcpPromptHandlers[name] = handler
}

func AppendDefintion(mcpPrompt *types.Prompt) {
	mcpPromptDefs = append(mcpPromptDefs, mcpPrompt)
}

func Reset() {
	mcpPromptDefs = make(mcpPromptDefinitions, 0)
	mcpPromptHandlers = make(PromptHandlers)
}

func Remove(name string) {
	delete(mcpPromptHandlers, name)
	mcpPromptDefs = slices.DeleteFunc(mcpPromptDefs, func(p *types.Prompt) bool {
		return p.Name == name
	})
}


