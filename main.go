package main

import (
	"encoding/json"
	"go-mcp/internal/mcp"
	"go-mcp/tools"
	"go-mcp/types"
	"os"
	"slices"

	"gopkg.hlmpn.dev/pkg/go-logger"
)

func main() {
	InitLogging("/mcp_log.log")

	if slices.Contains(os.Args, "-d") {
		writeToolList()
	}

	mcp.Scan()

}

func writeToolList() {
	// Get the same data structure as the http server
	tools := tools.GetMCPTools()

	response := types.ToolList{
		Tools: tools,
	}

	// Marshal to JSON and write to output.json
	jsonData, err := json.MarshalIndent(response, "", "  ")
	if err != nil {
		logger.LogErrorf("Error marshaling JSON: %v", err)
		return
	}

	err = os.WriteFile("output.json", jsonData, 0644)
	if err != nil {
		logger.LogErrorf("Error writing output.json: %v", err)
		return
	}
}
