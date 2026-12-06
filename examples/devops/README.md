# devops

Shows the `MCPObservability()` preset: read-only MCP resources for the server's
configuration, health and recent logs. Use it to let an operator ask what a
running server is doing.

```sh
go run ./examples/devops
```

The discovery document lists the resources `config://server/current`,
`health://server/status` and `logs://server/recent`:

```sh
curl -s http://127.0.0.1:8080/.well-known/mcp.json
```

Note: Add `--mcp-stdio` to serve MCP on stdio instead of HTTP.

Note: Read-only does not mean authenticated. The HTTP example binds to loopback.
