package mcp

const MCPProtocolVersion = "2025-03-26"

var MCPServerName string
var MCPServerVersion string

func SetServerInfo(name string, version string) {
	MCPServerName = name
	MCPServerVersion = version
}
