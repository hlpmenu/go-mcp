package gomcp

import "time"

// MCP Protocol Version
var MCPProtocolVersion = "2025-03-26"

const MCPProtocolVersion20250326 = "2025-03-26"
const MCPProtocolVersion20250618 = "2025-06-18"

// JSON-RPC Version
const JSONRPCVersion20 = "2.0"

// Cache duration for tools
const toolsCacheDuration = 30 * time.Second

// JSON-RPC Error codes
const (
	JSONRPCErrorParseError     = -32700 // Parse error - Invalid JSON was received by the server
	JSONRPCErrorInvalidRequest = -32600 // Invalid Request - The JSON sent is not a valid Request object
	JSONRPCErrorMethodNotFound = -32601 // Method not found - The method does not exist / is not available
	JSONRPCErrorInvalidParams  = -32602 // Invalid params - Invalid method parameter(s)
)

// Type constants
const (
	PromptTypeString = "string"
)
