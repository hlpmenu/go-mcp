package meta

import (
	"go-mcp/schema"
	"go-mcp/tools"
	"go-mcp/types"

	"gopkg.hlmpn.dev/pkg/go-logger"
)

func (fm FunctionMeta) Register() {
	// Create temporary FunctionMeta to leverage existing schema generation

	// Get the raw JSON schema and required fields in one call
	rawjson, required, err := fm.RawWithRequired()
	if err != nil {
		logger.LogErrorf("@MCP:Register: Error getting raw schema: %v", err)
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
