package mcp

import (
	"encoding/json"
	"fmt"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/stdio"

	jsonrpc "gopkg.hlmpn.dev/pkg/go-mcp/internal/json_rpc"
)

const (
	methodInitialize    = "initialize"
	methodToolsList     = "tools/list"
	methodToolsCall     = "tools/call"
	methodPrompts       = "prompts"
	methodNotifications = "notifications"
)

func Scan() {

	for stdio.Scan() {

		var request = &jsonrpc.JSONRPCRequest{}
		err := json.Unmarshal(stdio.InputBytes(), request)
		switch {
		case err != nil && stdio.InputLen() == 0:
			continue
		case err != nil:
			mcplog.Printf("Parse error: %v", err)
			sendError(nil, jsonrpc.JSONRPCErrorParseError, fmt.Sprintf("Parse error: %v", err))
			continue
		}

		mcplog.Printf("Method: %s, ID: %v", request.Method, request.ID)

		if request.Jsonrpc != jsonrpc.JSONRPCVersion20 {
			sendError(request.ID, jsonrpc.JSONRPCErrorInvalidRequest, "Invalid Request: jsonrpc version must be 2.0")
			continue
		}
		method := MCPMethod(request.Method)

		switch {
		case method == methodInitialize:
			result, err := handleInitialize(request.Params)
			if err != nil {
				sendError(request.ID, jsonrpc.JSONRPCErrorInvalidParams, err.Error())
			} else {
				sendResponse(request.ID, result)
			}

		case method == methodToolsList:
			result, err := handleToolsList(request.Params)
			if err != nil {
				sendError(request.ID, jsonrpc.JSONRPCErrorInvalidParams, err.Error())
			} else {
				sendResponse(request.ID, result)
			}

		case method == methodToolsCall:
			result, err := handleToolCall(request.Params)
			if err != nil {
				sendError(request.ID, jsonrpc.JSONRPCErrorInvalidParams, err.Error())
			} else {
				sendResponse(request.ID, *result)
			}

		case method.Prompts():
			result, err := handlePrompts(request.Params, request.Method)
			if err != nil {
				sendError(request.ID, jsonrpc.JSONRPCErrorInvalidParams, err.Error())
			} else {
				sendResponse(request.ID, result)
			}

		case method.Notifications():
			err := handleNotification(request.Params, request.Method)
			if err != nil {
				mcplog.Printf("Error handling notification: %v", err)
			}

		default:
			mcplog.Printf("Unknown method requested: %s", method)
			sendError(request.ID, jsonrpc.JSONRPCErrorMethodNotFound, "Method not found: "+request.Method)
		}
	}
	err := stdio.InputError()
	if err != nil {
		mcplog.Printf("Error reading input: %v", err)
	}

}
