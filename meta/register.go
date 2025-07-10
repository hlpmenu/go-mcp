package meta

import (
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/schema"
	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

func (fm FunctionMeta) Register() {
	// Create temporary FunctionMeta to leverage existing schema generation

	// Get the raw JSON schema and required fields in one call
	rawjson, required, err := fm.RawWithRequired()
	if err != nil {
		mcplog.Printf("Error generating schema for %s: %v", fm.Name, err)
		return
	}

	if len(required) == 0 {
		required = make([]string, 0)
	}

	// Create the InputSchema structure for MCP
	schema := schema.InputSchema{
		Type:                 "object",
		Properties:           rawjson,
		Required:             required,
		AdditionalProperties: false,
	}

	mcpTool := &types.Tool{
		Name:        fm.Name,
		Title:       &fm.Name,
		Description: fm.Description,
		InputSchema: schema,
	}

	// Add to both collections
	tools.AddHandler(fm.Name, fm.Handler)
	tools.AppendDefintion(mcpTool)

}
