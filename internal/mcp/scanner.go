package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/stdout"

	jsonrpc "gopkg.hlmpn.dev/pkg/go-mcp/internal/json_rpc"
)

func Scan() {
	if stdout.Enc == nil {
		stdout.Init()
	}
	scanner := bufio.NewScanner(os.Stdin)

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
			err := handleNotificationInitialized(request.Params)
			if err != nil {
				mcplog.Printf("Error handling initialized notification: %v", err)
			}

		case "notifications/cancelled":
			err := handleNotificationCancelled(request.Params)
			if err != nil {
				mcplog.Printf("Error handling cancelled notification: %v", err)
			}

		case "notifications/progress":
			err := handleNotificationProgress(request.Params)
			if err != nil {
				mcplog.Printf("Error handling progress notification: %v", err)
			}

		default:
			mcplog.Printf("Unknown method requested: %s", request.Method)
			sendError(enc, request.ID, jsonrpc.JSONRPCErrorMethodNotFound, "Method not found: "+request.Method)
		}
	}
	err := scanner.Err()
	if err != nil {
		mcplog.Printf("Error reading input: %v", err)
	}

}
