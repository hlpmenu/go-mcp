package types

import (
	"encoding/json"

	"gopkg.hlmpn.dev/pkg/go-mcp/schema"
)

// Updated to match MCP protocol
type ToolsCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type ToolsCallResult struct {
	Content []Content `json:"content"`
	IsError bool      `json:"isError"`
}

type Content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Tool struct {
	Name        string             `json:"name"`
	Title       *string            `json:"title,omitempty"`
	Description string             `json:"description"`
	InputSchema schema.InputSchema `json:"inputSchema"`
}

type ToolList struct {
	Tools []*Tool `json:"tools"`
}

type ToolsListResult struct {
	Tools      []*Tool `json:"tools"`
	NextCursor *string `json:"nextCursor,omitempty"`
}

type ToolsListParams struct {
	Cursor string `json:"cursor,omitempty"`
}
