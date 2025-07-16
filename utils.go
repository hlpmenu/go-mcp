package gomcp

import (
	"encoding/json"
	"errors"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/env"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/stdio"
	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
)

func DecodeParams[T any](input json.RawMessage) (T, error) {
	return tools.DecodeParams[T](input) //nolint:wrapcheck //
}

func NewResult(res any) (json.RawMessage, error) {
	return tools.NewResult(res) //nolint:wrapcheck //
}

func NewResultWithError(res any, err error) (json.RawMessage, error) {
	return tools.NewResultWithError(res, err) //nolint:wrapcheck //
}

func NewDirectResult(res any) (json.RawMessage, error) {
	return tools.NewDirectResult(res) //nolint:wrapcheck //
}

func WorkspaceDir() string {
	return env.PWD
}

func WriteRaw(data any) error {
	err := stdio.Encode(data)
	if err != nil {
		return errors.New("failed to write data Error: " + err.Error())
	}
	return nil
}
