# mcp-discovery

Three servers show different discovery policies, which control how MCP tools
are listed at `/.well-known/mcp.json`. Use it to hide tool names.

```sh
go run ./examples/mcp-discovery
```

```sh
# 8081: count only
curl http://localhost:8081/.well-known/mcp.json | jq '.capabilities.tools'
# 8082: adds "public_info" with an Authorization header
curl -H "Authorization: Bearer token" http://localhost:8082/.well-known/mcp.json | jq '.capabilities.tools'
# 8083: all three tools from localhost
curl http://localhost:8083/.well-known/mcp.json | jq '.capabilities.tools'
```

Note: Discovery policies change metadata presentation only; they do not authorize tool calls.
