# mcp-basic

This example exposes HyperServe's Model Context Protocol support over HTTP so
an MCP client can call application tools and read application resources. It
adds a custom tool and resource to the built-in ones.

```sh
go run ./examples/mcp-basic
```

List the tools; the result includes the custom `timestamp` tool:

```sh
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","method":"tools/list","id":1}'
```

Note: Run it from the repository root; the template and sandbox paths are relative to it.
