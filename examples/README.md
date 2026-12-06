# Examples

Start with the [catalogue](./catalogue/): one document collection served as
HTML, JSON, MCP and authenticated live updates. Each example below teaches one
thing; its README has the exact run command.

| Example | What it shows |
|---|---|
| [hello-world](./hello-world/) | One handler and application-owned shutdown |
| [middleware-basics](./middleware-basics/) | Global and prefix middleware, and their order |
| [binding](./binding/) | Typed JSON input and validation |
| [json-api](./json-api/) | A larger CRUD API |
| [configuration](./configuration/) | Defaults and left-to-right precedence |
| [deferred-init](./deferred-init/) | Health, readiness and slow startup |
| [static-files](./static-files/) | A confined asset directory beside an API route |
| [htmx-dynamic](./htmx-dynamic/) | Server-rendered templates with HTMX |
| [htmx-stream](./htmx-stream/) | HTMX updates over Server-Sent Events |
| [enterprise](./enterprise/) | TLS and security headers |
| [web-worker-csp](./web-worker-csp/) | The CSP allowance blob-backed Web Workers need |
| [auth](./auth/) | OpenID Connect tokens as HyperServe principals; a separate Go module |
| [websocket-demo](./websocket-demo/) | A WebSocket echo server with a browser client |
| [mcp-basic](./mcp-basic/) | A small MCP server |
| [mcp-cli](./mcp-cli/) | Flags that choose HTTP or stdio transport |
| [mcp-stdio](./mcp-stdio/) | MCP over stdio |
| [mcp-discovery](./mcp-discovery/) | Discovery visibility policies |
| [mcp-extensions](./mcp-extensions/) | Typed tools, resources and subscriptions |
| [devops](./devops/) | Opt-in MCP observability resources |
| [mcp-sse](./mcp-sse/) | The deprecated routed-SSE transport |
