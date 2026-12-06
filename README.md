# HyperServe

[![CI](https://github.com/osauer/hyperserve/actions/workflows/ci.yml/badge.svg)](https://github.com/osauer/hyperserve/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/osauer/hyperserve?label=release)](https://github.com/osauer/hyperserve/releases/latest)
[![Go reference](https://pkg.go.dev/badge/github.com/osauer/hyperserve/v2.svg)](https://pkg.go.dev/github.com/osauer/hyperserve/v2)
[![License: MIT](https://img.shields.io/github/license/osauer/hyperserve)](LICENSE)

HyperServe is a Go server library built on `net/http`. It brings middleware,
typed input, readiness, graceful shutdown, and optional streaming protocols
under one server while keeping standard handlers and `ServeMux` patterns.

Use it when those concerns should share one HTTP boundary and lifecycle. If a
service only needs routes and JSON, plain `net/http` is usually the better
choice. HyperServe does not provide an ORM, browser sessions, identity-provider
setup, or application authorization.

HyperServe is a private project.

## Quick start

HyperServe requires Go 1.27.4 or newer.

```sh
mkdir hello && cd hello
go mod init example.com/hello
go get github.com/osauer/hyperserve/v2@v2.3.0
```

Save this as `main.go`:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"

    "github.com/osauer/hyperserve/v2"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    app, err := hyperserve.New()
    if err != nil {
        log.Fatal(err)
    }

    app.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Hello, %s!\n", r.PathValue("name"))
    })

    if err := app.Run(ctx); err != nil {
        log.Fatal(err)
    }
}
```

Run `go run .`, then request `http://localhost:8080/hello/Ada`. Ctrl+C or
SIGTERM cancels the context; HyperServe drains what it started.

Next: the [document catalogue](./examples/catalogue/) is one complete
application, the [examples](./examples/) each teach one thing, and the
[Go reference](https://pkg.go.dev/github.com/osauer/hyperserve/v2) lists every
option.

## What to know before you build

- **Nothing is implicit.** `New()` reads no file and no environment variable
  unless you pass `WithConfigFile` or `WithEnvironment`. Options apply left to
  right; later ones win.
- **You own the process.** The application owns signals, the root context and
  authorization. `Run(ctx)` follows your context; handlers use `r.Context()`
  and must stop when it is cancelled.
- **Handlers and middleware are standard.** Routes are `net/http.ServeMux`
  patterns. Middleware is `func(http.Handler) http.Handler`. `Use` middleware
  wraps `UsePrefix` middleware, and within each the first registered is the
  outermost. `New` installs request metrics, logging and panic recovery
  outside both. The default log level is WARN, so a healthy server is silent;
  `WithLogLevel("INFO")` shows requests.
- **Capabilities are off until chosen.** Templates, static files, TLS, the
  health listener, MCP and browser security headers
  (`app.Use(hyperserve.SecureWeb(app.Options()))`) each need an explicit
  option or call.
- **Rate limiting is a separate package.** One `ratelimit.New` value keeps
  one set of per-client quotas. It identifies clients by connection address and ignores
  forwarding headers unless you
  [name your proxies](./docs/PRODUCTION.md#rate-limiting).

## Packages

| Import path | Purpose |
|---|---|
| `github.com/osauer/hyperserve/v2` | Server, middleware, lifecycle, typed input, pages, MCP wiring |
| `.../v2/auth` | Request authentication and principals |
| `.../v2/jsonrpc` | JSON-RPC 2.0 engine |
| `.../v2/mcp` | MCP handler, transports, tools and resources |
| `.../v2/mcp/builtin` | Opt-in built-in MCP tools and resources |
| `.../v2/ratelimit` | Bounded rate-limit middleware |
| `.../v2/sse` | Server-Sent Events with bounded writes |
| `.../v2/websocket` | WebSocket server and client |

The only external runtime dependency is `golang.org/x/time`, used by
`ratelimit`. Only the latest release receives fixes; see
[API stability](./docs/API_STABILITY.md).

## Generate a service

```sh
go install github.com/osauer/hyperserve/v2/cmd/hyperserve-init@v2.3.0
hyperserve-init --module github.com/acme/payments
cd payments
go run ./cmd/server
```

The generated application owns its configuration, lifecycle and rate limit.
MCP is off, because the generator cannot choose your authorization policy.
Behind a proxy, name the proxy ranges before you trust the limiter's client
identity.

## Documentation

- [Production](./docs/PRODUCTION.md): proxies, TLS, health checks, limits
- [MCP](./docs/MCP_GUIDE.md) and [WebSocket](./docs/WEBSOCKET_GUIDE.md)
- [Upgrading](./docs/MIGRATING.md) and [API stability](./docs/API_STABILITY.md)
- [Architecture](./ARCHITECTURE.md) and [decision records](./docs/DECISIONS.md)
- [Contributing](./CONTRIBUTING.md) and [security policy](./SECURITY.md)

MIT, see [LICENSE](./LICENSE).
