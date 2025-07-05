package types

import "encoding/json"

// Prompt types - following MCP specification
type Prompt struct {
	Name        string           `json:"name"`
	Description *string          `json:"description,omitempty"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

type PromptArgument struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Required    bool    `json:"required,omitempty"`
}

type PromptMessage struct {
	Role    string        `json:"role"` // "user" or "assistant"
	Content PromptContent `json:"content"`
}

type PromptContent struct {
	Type     string            `json:"type"`
	Text     *string           `json:"text,omitempty"`
	Data     *string           `json:"data,omitempty"`
	MimeType *string           `json:"mimeType,omitempty"`
	Resource *EmbeddedResource `json:"resource,omitempty"`
}

type EmbeddedResource struct {
	URI      string  `json:"uri"`
	MimeType string  `json:"mimeType"`
	Text     *string `json:"text,omitempty"`
	Blob     *string `json:"blob,omitempty"`
}

// Prompts API request/response types
type PromptsListParams struct {
	Cursor *string `json:"cursor,omitempty"`
}

type PromptsListResult struct {
	Prompts    []*Prompt `json:"prompts"`
	NextCursor *string   `json:"nextCursor,omitempty"`
}

type PromptsGetParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type PromptsGetResult struct {
	Description *string         `json:"description,omitempty"`
	Messages    []PromptMessage `json:"messages"`
}

type PromptFunc = ToolFunc
