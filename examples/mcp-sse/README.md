# mcp-sse

Demonstrates HyperServe's proprietary routed-SSE compatibility mode. This is
not MCP 2026-07-28 Streamable HTTP; new MCP clients should use the POST
transport documented in [MCP_GUIDE.md](../../docs/MCP_GUIDE.md).

```sh
# Terminal 1
go run ./examples/mcp-sse -mode=server

# Terminal 2
go run ./examples/mcp-sse -mode=client
```

The client lists the tools and calls `echo`. Each POST returns 202 and the
result arrives as an SSE event. Press Ctrl+C to stop the client.

Note: The server opts in with `hyperserve.WithMCPLegacyRoutedSSE(true)`.
