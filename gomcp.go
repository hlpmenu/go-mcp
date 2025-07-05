package gomcp

import (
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
	_ = InitLogging(logFilePath)
	RunMCP()
}
