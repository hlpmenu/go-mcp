package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

var (
	ErrInvalidToolCallParams = errors.New("invalid tools/call params")
)

var initializeBytes = getInitializeBytes()

func getInitializeBytes() json.RawMessage {
	result := &types.InitializeResult{
		ProtocolVersion: MCPProtocolVersion,
		Capabilities: types.ServerCapabilities{
			Tools: &types.ToolsCapability{
				ListChanged: true,
			},
			Resources: &types.ResourcesCapability{
				Subscribe:   false,
				ListChanged: true,
			},
			Prompts: &types.PromptsCapability{
				ListChanged: true,
			},
		},
		ServerInfo: types.ServerInfo{
			Name:    MCPServerName,
			Version: MCPServerVersion,
		},
	}

	bytes, err := json.Marshal(result)
	if err != nil {
		panic(fmt.Sprintf("Failed to marshal initialize result: %v", err))
	}

	return json.RawMessage(bytes)
}

const (
	methodInitialize    = "initialize"
	methodTools         = "tools"
	methodPrompts       = "prompts"
	methodNotifications = "notifications"
)

type MCPMethod string

func (m MCPMethod) Contains(s string) bool {
	return strings.Contains(string(m), s+"/")
}
func (m MCPMethod) Initialize() bool {
	return m.Contains(methodInitialize)
}
func (m MCPMethod) Notifications() bool {
	return m.Contains(methodNotifications)
}
func (m MCPMethod) Prompts() bool {
	return m.Contains(methodPrompts)
}
func (m MCPMethod) Tools() bool {
	return m.Contains(methodTools)
}

func handleInitialize(_ json.RawMessage) (json.RawMessage, error) {
	// var initParams types.InitializeParams
	// err := json.Unmarshal(params, &initParams)
	// if err != nil {
	// 	return nil, fmt.Errorf("invalid initialize params: %w", err)
	// }

	// Return the pre-marshaled JSON bytes
	return initializeBytes, nil
}

func handleToolCall(params json.RawMessage) (*types.ToolsCallResult, error) {
	var callParams types.ToolsCallParams
	err := json.Unmarshal(params, &callParams)
	if err != nil {
		return nil, errors.Join(ErrInvalidToolCallParams, err)
	}

	return callTool(callParams.Name, callParams.Arguments)
}
