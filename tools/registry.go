package tools

import (
	"fmt"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
	"slices"
)

type ToolHandlers map[string]types.ToolFunc
type mcpDefinitions []*types.Tool

var (
	mcpToolDefs     = make(mcpDefinitions, 0)
	mcpToolHandlers = make(ToolHandlers)
)

// Global functions to expose internal vars
func GetMCPTool(name string) (types.ToolFunc, error) {
	handler, ok := mcpToolHandlers[name]
	if !ok {
		return nil, fmt.Errorf("tool %q not found", name)
	}
	return handler, nil
}

func GetMCPTools() []*types.Tool {
	return mcpToolDefs
}

// Add adds a new MCP tool handler to the map
func AddHandler(name string, handler types.ToolFunc) {
	mcplog.Printf("Registering tool %s", name)
	mcpToolHandlers[name] = handler
}

func AppendDefintion(mcpTool *types.Tool) {
	mcpToolDefs = append(mcpToolDefs, mcpTool)
}

func Reset() {
	mcpToolDefs = make(mcpDefinitions, 0)
	mcpToolHandlers = make(ToolHandlers)
}

func Remove(name string) {
	delete(mcpToolHandlers, name)
	mcpToolDefs = slices.DeleteFunc(mcpToolDefs, func(t *types.Tool) bool {
		return t.Name == name
	})
}
