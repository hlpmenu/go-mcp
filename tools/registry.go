package tools

import (
	"fmt"
	"slices"
	"sync"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

type toolHandlers struct {
	mu   sync.RWMutex
	data map[string]types.ToolFunc
}

type toolDefinitions struct {
	mu   sync.RWMutex
	data []*types.Tool
}

var (
	mcpToolDefs     = &toolDefinitions{data: make([]*types.Tool, 0)}
	mcpToolHandlers = &toolHandlers{data: make(map[string]types.ToolFunc)}
)

// Non-exported methods for toolHandlers
func (th *toolHandlers) get(name string) (types.ToolFunc, bool) {
	th.mu.RLock()
	defer th.mu.RUnlock()
	handler, ok := th.data[name]
	return handler, ok
}

func (th *toolHandlers) add(name string, handler types.ToolFunc) {
	th.mu.Lock()
	defer th.mu.Unlock()
	th.data[name] = handler
}

func (th *toolHandlers) remove(name string) {
	th.mu.Lock()
	defer th.mu.Unlock()
	delete(th.data, name)
}

func (th *toolHandlers) reset() {
	th.mu.Lock()
	defer th.mu.Unlock()
	th.data = make(map[string]types.ToolFunc)
}

// Non-exported methods for toolDefinitions
func (td *toolDefinitions) getAll() []*types.Tool {
	td.mu.RLock()
	defer td.mu.RUnlock()
	// Return a copy to prevent external modifications
	result := make([]*types.Tool, len(td.data))
	copy(result, td.data)
	return result
}

func (td *toolDefinitions) append(tool *types.Tool) {
	td.mu.Lock()
	defer td.mu.Unlock()
	td.data = append(td.data, tool)
}

func (td *toolDefinitions) remove(name string) {
	td.mu.Lock()
	defer td.mu.Unlock()
	td.data = slices.DeleteFunc(td.data, func(t *types.Tool) bool {
		return t.Name == name
	})
}

func (td *toolDefinitions) reset() {
	td.mu.Lock()
	defer td.mu.Unlock()
	td.data = make([]*types.Tool, 0)
}

// Global functions to expose internal vars
func GetMCPTool(name string) (types.ToolFunc, error) {
	handler, ok := mcpToolHandlers.get(name)
	if !ok {
		return nil, fmt.Errorf("tool %q not found", name)
	}
	return handler, nil
}

func GetMCPTools() []*types.Tool {
	return mcpToolDefs.getAll()
}

// Add adds a new MCP tool handler to the map
func AddHandler(name string, handler types.ToolFunc) {
	mcplog.Printf("Registering tool %s", name)
	mcpToolHandlers.add(name, handler)
}

func AppendDefintion(mcpTool *types.Tool) {
	mcpToolDefs.append(mcpTool)
}

func Reset() {
	mcpToolDefs.reset()
	mcpToolHandlers.reset()
}

func Remove(name string) {
	mcpToolHandlers.remove(name)
	mcpToolDefs.remove(name)
}
