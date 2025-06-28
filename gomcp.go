package gomcp

import (
	"encoding/json"
	"go-mcp/internal/mcp"
	"go-mcp/tools"
	"go-mcp/types"
	"os"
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

	err = os.WriteFile("output.json", jsonData, 0644)
	if err != nil {
		LogPrintf("Error writing tool list: %v", err)
		return
	}
}
