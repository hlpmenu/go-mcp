package gomcp_test

import (
	"encoding/json"

	"gopkg.hlmpn.dev/pkg/go-mcp/meta"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

var testPromptMeta = meta.PromptMeta{
	Prompt: types.Prompt{
		Name:        "test_prompt",
		Description: strPtr("A test prompt"),
	},
	Handler: func(_ json.RawMessage, workspaceDir string) (json.RawMessage, error) {
		response := map[string]interface{}{
			"description": "A test prompt",
			"messages": []map[string]interface{}{
				{
					"role": "user",
					"content": map[string]interface{}{
						"type": "text",
						"text": "This is a test prompt message",
					},
				},
			},
		}
		return json.Marshal(response)
	},
}

var testTool = meta.FunctionMeta{
	Name:        "test_tool",
	Description: "A test tool",
	Schema:      &types.ToolsCallParams{},
	Handler: func(args json.RawMessage, workspaceDir string) (json.RawMessage, error) {
		return nil, nil
	},
}

func strPtr(s string) *string {
	return &s
}

func init() {
	testPromptMeta.Register()
	testTool.Register()
}
