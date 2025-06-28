package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go-mcp/internal/mcplog"
	"os"

	jsonrpc "go-mcp/internal/json_rpc"
)

func Scan() {

	scanner := bufio.NewScanner(os.Stdin)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		var request = &jsonrpc.JSONRPCRequest{}
		err := json.Unmarshal([]byte(line), request)
		if err != nil {
			mcplog.Printf("Parse error: %v", err)
			sendError(enc, nil, jsonrpc.JSONRPCErrorParseError, fmt.Sprintf("Parse error: %v", err))
			continue
		}

		mcplog.Printf("Method: %s, ID: %v", request.Method, request.ID)

		if request.Jsonrpc != jsonrpc.JSONRPCVersion20 {
			sendError(enc, request.ID, jsonrpc.JSONRPCErrorInvalidRequest, "Invalid Request: jsonrpc version must be 2.0")
			continue
		}

		switch request.Method {
		case "initialize":
			result, err := handleInitialize(request.Params)
			if err != nil {
				sendError(enc, request.ID, jsonrpc.JSONRPCErrorInvalidParams, err.Error())
			} else {
				sendResponse(enc, request.ID, result)
			}

		case "tools/list":
			result, err := handleToolsList(request.Params)
			if err != nil {
				sendError(enc, request.ID, jsonrpc.JSONRPCErrorInvalidParams, err.Error())
			} else {
				sendResponse(enc, request.ID, result)
			}

		case "tools/call":
			result, err := handleToolCall(request.Params)
			if err != nil {
				sendError(enc, request.ID, jsonrpc.JSONRPCErrorInvalidParams, err.Error())
			} else {
				sendResponse(enc, request.ID, *result)
			}

		case "notifications/initialized":
			// This is a notification from client indicating it's ready
			// Notifications don't require responses, so we just acknowledge it
			mcplog.Printf("Client initialized notification received")

		default:
			mcplog.Printf("Unknown method requested: %s", request.Method)
			sendError(enc, request.ID, jsonrpc.JSONRPCErrorMethodNotFound, fmt.Sprintf("Method not found: %s", request.Method))
		}
	}
	err := scanner.Err()
	if err != nil {
		mcplog.Printf("Error reading input: %v", err)
	}

}
