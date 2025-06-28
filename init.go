package main

import (
	"encoding/json"
	"errors"
	"go-mcp/internal/debug"
	"go-mcp/meta"
	"go-mcp/tools"
)

func init() {
	meta.FunctionMeta{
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
	}.Register()
}
