package main

import (
	"encoding/json"
	gomcp "go-mcp"
	"go-mcp/meta"
	"log"
	"os"

	"errors"
)

type TestToolParams struct {
	ValidationString string `json:"validation_string" description:"A string to validate the tool is working"`
}

var testtool = meta.FunctionMeta{
	Name:        "test_usage",
	Description: "A simple test tool that echoes back the input with a timestamp.",
	Schema:      &TestToolParams{},
	Handler: func(args json.RawMessage, workspaceDir string) (json.RawMessage, error) {
		params, err := gomcp.DecodeParams[TestToolParams](args)
		if err != nil {
			return nil, err
		}
		if params.ValidationString != "test" {
			return gomcp.NewResultWithError("invalid message", errors.New("invalid message"))
		}
		return gomcp.NewResult("tool call successful")
	},
}

func main() {
	f, _ := os.Open("test_usage.log")
	defer f.Close()
	log.SetOutput(f)
	gomcp.SetServerinfo("test_usage", "0.0.1")
	gomcp.RegisterTools([]*meta.FunctionMeta{&testtool})
	gomcp.RunMCPWithLogging("test_usage.log")
}
