package gomcp

import (
	"encoding/json"

	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
)

func DecodeParams[T any](input json.RawMessage) (T, error) {
	return tools.DecodeParams[T](input)
}

func NewResult(res any) (json.RawMessage, error) {
	return tools.NewResult(res)
}

func NewResultWithError(res any, err error) (json.RawMessage, error) {
	return tools.NewResultWithError(res, err)
}

func NewDirectResult(res any) (json.RawMessage, error) {
	return tools.NewDirectResult(res)
}
