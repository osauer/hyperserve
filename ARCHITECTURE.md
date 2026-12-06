# Architecture

HyperServe is one HTTP boundary built on `net/http`. The root package
coordinates routing, middleware, configuration, readiness and lifecycle.
Authentication, rate limiting, SSE, WebSocket, JSON-RPC and MCP live in
packages that work without it.
[ADR-0019](./docs/0019-v2-maintenance.md) is the current contract; earlier
decisions are in the [decision records](./docs/DECISIONS.md).

## Public package graph

```text
hyperserve root ──> mcp ──> jsonrpc
       │
       └──────────> websocket

mcp/builtin ──> hyperserve root + mcp

ratelimit ──> standard library + golang.org/x/time/rate
auth      ──> standard library
sse       ──> standard library
```

- The root package never imports `mcp/builtin` or `ratelimit`. Builtins
  register themselves from `mcp/builtin.init`, so an application that wants
  them imports that package, usually with a blank import.
- `golang.org/x/time/rate` is the only external runtime dependency. Developer
  tools and the MCP conformance SDK live in `tools/go.mod` and never reach an
  application's module graph.
- WebSocket, JSON-RPC and MCP are implemented here, so HyperServe carries
  that protocol and security code itself.

`internal/archcheck` enforces this graph.

## What the server owns

`Server` owns its listeners, the `ServeMux`, the middleware plan, readiness
state, its logger and metrics, the template and static roots it was told to
open, and the MCP handler it constructs.

It does not own process signals, application goroutines, authorization,
sessions, reconnection policy or rate-limit quota state.

## Rules that hold everywhere

- `hyperserve.New` is deterministic. Files and environment enter only through
  `WithConfigFile` and `WithEnvironment`.
- `UsePrefix("/api", ...)` matches `/api` and `/api/users`, not `/apiv2`.
- MCP discovery filtering controls visibility, not access. Authentication
  middleware must protect the MCP endpoint itself.
- WebSocket origin checks and MCP origin validation defend against browsers;
  they do not authenticate users.
- Static serving is confined with `os.Root` and fails if the root cannot be
  opened.
- The TLS listener accepts TLS 1.3 only and refuses weak certificate keys at
  startup ([ADR-0020](docs/0020-tls-hardening.md)).

## Changing a boundary

A package-boundary or lifecycle change needs a new ADR, tests at the changed
boundary, and `make check`, `make test-race` and `make fuzz-smoke`. A public
behaviour change also needs a throwaway consumer that proves it.
