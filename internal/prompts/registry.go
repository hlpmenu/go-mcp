package prompts

import (
	"fmt"
	"slices"
	"sync"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

type promptHandlers struct {
	mu   sync.RWMutex
	data map[string]types.PromptFunc
}

type promptDefinitions struct {
	mu   sync.RWMutex
	data []*types.Prompt
}

var (
	mcpPromptDefs     = &promptDefinitions{data: make([]*types.Prompt, 0)}
	mcpPromptHandlers = &promptHandlers{data: make(map[string]types.PromptFunc)}
)

// Non-exported methods for promptHandlers
func (ph *promptHandlers) get(name string) (types.PromptFunc, bool) {
	ph.mu.RLock()
	defer ph.mu.RUnlock()
	handler, ok := ph.data[name]
	return handler, ok
}

func (ph *promptHandlers) add(name string, handler types.PromptFunc) {
	ph.mu.Lock()
	defer ph.mu.Unlock()
	ph.data[name] = handler
}

func (ph *promptHandlers) remove(name string) {
	ph.mu.Lock()
	defer ph.mu.Unlock()
	delete(ph.data, name)
}

func (ph *promptHandlers) reset() {
	ph.mu.Lock()
	defer ph.mu.Unlock()
	ph.data = make(map[string]types.PromptFunc)
}

// Non-exported methods for promptDefinitions
func (pd *promptDefinitions) getAll() []*types.Prompt {
	pd.mu.RLock()
	defer pd.mu.RUnlock()
	// Return a copy to prevent external modifications
	result := make([]*types.Prompt, len(pd.data))
	copy(result, pd.data)
	return result
}

func (pd *promptDefinitions) append(prompt *types.Prompt) {
	pd.mu.Lock()
	defer pd.mu.Unlock()
	pd.data = append(pd.data, prompt)
}

func (pd *promptDefinitions) remove(name string) {
	pd.mu.Lock()
	defer pd.mu.Unlock()
	pd.data = slices.DeleteFunc(pd.data, func(p *types.Prompt) bool {
		return p.Name == name
	})
}

func (pd *promptDefinitions) reset() {
	pd.mu.Lock()
	defer pd.mu.Unlock()
	pd.data = make([]*types.Prompt, 0)
}

// Global functions to expose internal vars
func GetMCPPrompt(name string) (types.PromptFunc, error) {
	handler, ok := mcpPromptHandlers.get(name)
	if !ok {
		return nil, fmt.Errorf("prompt %q not found", name)
	}
	return handler, nil
}

func GetMCPPrompts() []*types.Prompt {
	return mcpPromptDefs.getAll()
}

// Add adds a new MCP prompt handler to the map
func AddHandler(name string, handler types.PromptFunc) {
	mcplog.Printf("Registering prompt %s", name)
	mcpPromptHandlers.add(name, handler)
}

func AppendDefintion(mcpPrompt *types.Prompt) {
	mcpPromptDefs.append(mcpPrompt)
}

func Reset() {
	mcpPromptDefs.reset()
	mcpPromptHandlers.reset()
}

func Remove(name string) {
	mcpPromptHandlers.remove(name)
	mcpPromptDefs.remove(name)
}


