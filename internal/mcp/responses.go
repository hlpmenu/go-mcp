package mcp

import (
	"encoding/json"

	jsonrpc "gopkg.hlmpn.dev/pkg/go-mcp/internal/json_rpc"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/stdout"
)

func sendResponse(id any, result any) {
	response := jsonrpc.NewJSONRPCResponse(id, result)

	// Log the actual JSON being sent to file
	if jsonBytes, err := json.Marshal(response); err == nil {
		mcplog.Printf("Sending response: %s", string(jsonBytes))
	}

	if err := stdout.Enc.Encode(response); err != nil {
		mcplog.Printf("Error encoding response: %v", err)
	}
}

func sendError(id any, code int, message string) {
	response := jsonrpc.NewJSONRPCErrorResponse(id, jsonrpc.JSONRPCError{
		Code:    code,
		Message: message,
	})

	if err := stdout.Enc.Encode(response); err != nil {
		// Error encoding error response - silently ignore to avoid stdout pollution
	}
}

func SendResponse(response interface{}) {
	jsonBytes, err := json.Marshal(response)
	if err == nil {
		mcplog.Printf("Sending response: %s", string(jsonBytes))
	} else {
		mcplog.Printf("Error encoding response: %v", err)
	}
}
