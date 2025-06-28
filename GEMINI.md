Here is a reference to where the source of the code you will use to create the new external mcp package is located.


1. The tool generation code is located in:
- The mcp package of that project:
`/var/web_dev/services/jarvis/internal/mcp"
and it piggybacks of the normal ai tools pkg:
`/var/web_dev/services/jarvis/internal/features/toolhandlers"

Note, what you need is the core types from those packages,
which would be:

The tool handler: MCPToolHandler
The Tool definition MCPFunctionMeta
But with the difference that you dont need to

