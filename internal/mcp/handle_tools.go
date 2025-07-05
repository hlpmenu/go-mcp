package mcp

import (
	"encoding/json"
	"errors"
	"strings"
)

func handleTools(params json.RawMessage, method string) (any, error) {
	method = strings.TrimPrefix(method, "tools/")
	switch method {
	case "list":
		return handleToolsList(params)
	case "call":
		return handleToolCall(params)
	default:
		return nil, errors.New("unknown tools method requested: " + method)
	}
}
