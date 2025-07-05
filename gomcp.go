package gomcp

import (
	"encoding/json"
	"os"

	"gopkg.hlmpn.dev/pkg/go-mcp/tools"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcp"
)

func SetServerinfo(servername string, serverversion string) {
	if servername == "" {
		servername = "unknown"
	}
	if serverversion == "" {
		serverversion = "unknown"
	}
	mcp.SetServerInfo(servername, serverversion)
}

func RunMCP() {
	mcp.Scan()
}

func RunMCPWithLogging(logFilePath string) {
	InitLogging(logFilePath)
	RunMCP()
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
		LogPrintf("Error marshaling tool list: %v", err)
		return
	}

	err = os.WriteFile("output.json", jsonData, 0600)
	if err != nil {
		LogPrintf("Error writing tool list: %v", err)
		return
	}
}
