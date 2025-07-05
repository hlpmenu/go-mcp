package meta

import (
	"encoding/json"

	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

type FunctionMeta struct {
	Name        string
	Description string
	Handler     types.ToolFunc
	Schema      any
	//nolint:unused //
	jsonschema json.RawMessage // cached raw json properties schema generated once in Register()
	required   []string
}

// RawWithRequired wraps Raw() but also returns the required fields slice
// This is useful for external packages that need both the raw JSON properties
// and the required field names (like MCP registration)
func (meta *FunctionMeta) RawWithRequired() (json.RawMessage, []string, error) {
	raw, err := meta.Raw()
	if err != nil {
		return nil, nil, err
	}

	return raw, meta.required, nil
}
