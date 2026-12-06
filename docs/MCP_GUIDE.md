# MCP

HyperServe can expose application tools and resources to MCP clients on the
same server as ordinary handlers. Start from the
[basic example](../examples/mcp-basic/) or the
[stdio example](../examples/mcp-stdio/).

## Enable and protect

```go
import (
    "github.com/osauer/hyperserve/v2"
    "github.com/osauer/hyperserve/v2/auth"
    "github.com/osauer/hyperserve/v2/mcp"
)

app, err := hyperserve.New(hyperserve.WithMCPSupport("service", "1.0.0"))
// ...
app.UsePrefix(app.Options().MCPEndpoint, auth.Require(auth.Bearer(verifier)))
```

MCP is off until `WithMCPSupport`. Nothing protects the endpoint until you
attach authentication as above. `verifier` is your `auth.TokenVerifier` (see
the [auth example](../examples/auth/)). It must return `auth.ErrUnauthenticated`
for a bad token and a principal with both `Issuer` and `Subject` for a good
one; anything else answers `500`.

That middleware does not cover discovery. `/.well-known/mcp.json` sits outside
the endpoint and by default lists tool and resource names to anyone. Pass
`hyperserve.WithMCPDiscoveryPolicy(mcp.DiscoveryNone)`, `mcp.DiscoveryCount`
or `mcp.DiscoveryAuthenticated` to change that. Discovery settings change what
is listed, never who may call.

`hyperserve.MCPDev()` and `hyperserve.MCPObservability()`, passed to
`WithMCPSupport`, select built-in tools and resources, which exist only if you
also import `_ "github.com/osauer/hyperserve/v2/mcp/builtin"`.
`MCPDev()` exposes status, routes, middleware layout and logs: never use it in
production. `MCPObservability()` is read-only (`config://server/current`,
`health://server/status`, `logs://server/recent`) and still needs
authentication.

HyperServe does not parse flags. Translate your own flags into options, or
pass `WithEnvironment()` to accept `HS_MCP_ENABLED`, `HS_MCP_DEV` and
`HS_MCP_OBSERVABILITY`.

## Protocol

`/mcp` (the default endpoint) speaks MCP 2026-07-28 Streamable HTTP: every
request is a new POST, finite requests return JSON, and `subscriptions/listen`
returns a stream.

```bash
curl -X POST http://localhost:8080/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -H 'MCP-Protocol-Version: 2026-07-28' \
  -H 'Mcp-Method: tools/list' \
  -d '{
    "jsonrpc":"2.0",
    "method":"tools/list",
    "params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}},
    "id":1
  }'
```

- The headers must mirror the body. `tools/call` and `resources/read` also
  need `Mcp-Name`. A request that sends `MCP-Protocol-Version` with missing,
  duplicate or mismatched metadata is rejected.
- A POST without that header is treated as an MCP 2025-11-25 client and
  answered without sessions or resumability.
- Request bodies are limited to 4 MiB. A tool call times out after 30 seconds
  by default.
- HyperServe does not negotiate down. A stdio client that only
  accepts `2025-06-18` needs `hyperserve.WithMCPProtocolVersion("2025-06-18")`.
- Stdio uses the same handler: `WithMCPSupport(name, version, mcp.OverStdio())`
  and `RunStdio()`.

## Tools and resources

Register before `Run` or `RunStdio`. Prefer one typed tool per verb:

```go
type CreatePostArgs struct {
    Title  string `json:"title"  validate:"required,max=200"`
    Author string `json:"author" validate:"required"`
}

func (b *Blog) Create(ctx context.Context, args CreatePostArgs) (Post, error) {
    return b.create(args) // args is already decoded and validated.
}

err := app.RegisterMCPTool(mcp.NewTypedTool("create_post", "Create a blog post.", blog.Create))
```

- The input and output schemas come from the Go types and the `json`,
  `validate` and `mcp:"desc=…"` tags.
- A scalar or array result is wrapped as `{"result": ...}`. A nil result is a
  tool error; return an empty slice for an empty list.
- Cross-field rules and custom JSON shapes are not derived. Build those tools
  by hand with `mcp.NewTool(name)...Build()`.
- `app.RegisterMCPResource` serves one fixed URI;
  `app.RegisterMCPResourceTemplate` serves a family such as `quotes://{symbol}`.
- `app.RegisterMCPNamespace("daw", ...)` prefixes names: tool `play` becomes
  `mcp__daw__play`.

The [extensions example](../examples/mcp-extensions/) shows each of these.

## Subscriptions

A resource template that implements `mcp.SubscribableResourceTemplate` can
push updates. The client POSTs `subscriptions/listen` with the URIs it wants
(at most 128) and keeps the response open. Each update names only the URI; the
client then calls `resources/read`.

- A stream queues 32 events and then blocks the producer; nothing is dropped.
  `emit.Update` returns an error once the client is gone, and your `Subscribe`
  must return on that error or on context cancellation.
- There are no event IDs and no resume. A client that reconnects subscribes
  again.

## Connect a client

```json
{
  "mcpServers": {
    "myapp": { "type": "http", "url": "http://localhost:8080/mcp" }
  }
}
```

If the endpoint is protected, configure the client to send your token.

For a remote server, forward its loopback listener over SSH and keep the
tunnel open while the client is connected:

```bash
ssh -N -o StrictHostKeyChecking=yes -L 127.0.0.1:18080:127.0.0.1:8080 prod-server
```

```json
{
  "mcpServers": {
    "prod-monitor": {
      "type": "http",
      "url": "http://127.0.0.1:18080/mcp"
    }
  }
}
```

The tunnel protects the network hop but does not add application
authentication or authorization.

## Deprecated routed SSE

Before Streamable HTTP, HyperServe had its own transport: a long-lived GET
stream, with POSTs routed to it by `X-SSE-Client-ID` and `X-SSE-Binding`
headers. It is off unless `WithMCPLegacyRoutedSSE(true)` and exists only for
clients that have not migrated. The binding token is a credential; never log
it. See the [mcp-sse example](../examples/mcp-sse/).
