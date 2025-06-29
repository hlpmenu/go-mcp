package gomcp_test

import (
	"encoding/json"
	"errors"
	gompc "gopkg.hlmpn.dev/pkg/go-mcp"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/debug"
	"gopkg.hlmpn.dev/pkg/go-mcp/meta"
	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"os"
	"testing"
)

func TestRegisterTool(t *testing.T) {
	var workspace string
	workspace = os.Getenv("PWD")
	os.Setenv("WORKSPACE_FOLDER_PATHS", workspace)
	testTool := meta.FunctionMeta{
		Name:        "go_mpc_package_debug_tool",
		Description: "A simple test tool that echoes back the input with a timestamp.",
		Schema:      &debug.TestToolParams{},
		Handler: func(args json.RawMessage, workspaceDir string) (json.RawMessage, error) {
			params, err := tools.DecodeParams[debug.TestToolParams](args)
			if err != nil {
				return nil, err
			}
			if params.ValidationString != "test" {
				return tools.NewResultWithError("invalid message", errors.New("invalid message"))
			}
			return tools.NewResult("tool call successful")
		},
	}

	gompc.RegisterTools([]*meta.FunctionMeta{&testTool})
	gompc.InitLogging("/mcp_log.log")

	if !gompc.IsRegistered("go_mpc_package_debug_tool") {
		t.Errorf("Expected tool to be registered")
	}
	for _, tool := range gompc.GetMCPTools() {
		mcplog.Printf("Tool: %s", tool.Name)
	}

}
