package jsonrpc

import "encoding/json"

// JSON-RPC 2.0 base types
type JSONRPCRequest struct {
	Jsonrpc string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	Jsonrpc string        `json:"jsonrpc"`
	ID      any           `json:"id"`
	Result  any           `json:"result,omitempty"`
	Error   *JSONRPCError `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type JSONRPCNotification struct {
	Jsonrpc string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

func NewJSONRPCResponse(id any, result any) *JSONRPCResponse {
	return &JSONRPCResponse{
		Jsonrpc: JSONRPCVersion20,
		ID:      id,
		Result:  result,
	}
}

func NewJSONRPCErrorResponse(id any, e JSONRPCError) *JSONRPCResponse {
	return &JSONRPCResponse{
		Jsonrpc: JSONRPCVersion20,
		ID:      id,
		Error:   &e,
	}
}

func NewJSONRPCNotification(method string, params json.RawMessage) *JSONRPCNotification {
	return &JSONRPCNotification{
		Jsonrpc: JSONRPCVersion20,
		Method:  method,
		Params:  params,
	}
}
