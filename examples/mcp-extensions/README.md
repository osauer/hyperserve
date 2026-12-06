# mcp-extensions

This example registers an in-memory blog domain as MCP tools and a resource
template. It contrasts `mcp.NewTypedTool`, which derives schemas from Go types,
with the `mcp.NewTool` builder.

```sh
go run ./examples/mcp-extensions
```

List the registered tools: `create_post`, `get_post`, `list_posts`,
`delete_post` and `search_posts`.

```sh
curl -s -X POST localhost:8080/mcp -H 'Content-Type: application/json' \
     -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

Note: This program has no authentication and stores data only in memory. Keep it on a development listener.
