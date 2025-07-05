package mcp

import "errors"

var (
	ErrInvalidToolName          = errors.New("invalid tool name")
	ErrToolDoesNotExist         = errors.New("tool does not exist")
	ErrInvalidToolCallParams    = errors.New("invalid tools/call params")
	ErrInvalidPromptsListParams = errors.New("invalid prompts/list params")
	ErrInvalidPromptsGetParams  = errors.New("invalid prompts/get params")
	ErrPromptNameRequired       = errors.New("prompt name is required")
)
