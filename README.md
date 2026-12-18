# HyperServe

[![CI](https://github.com/osauer/hyperserve/actions/workflows/ci.yml/badge.svg)](https://github.com/osauer/hyperserve/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/osauer/hyperserve?label=release)](https://github.com/osauer/hyperserve/releases/latest)
[![Go reference](https://pkg.go.dev/badge/github.com/osauer/hyperserve/v2.svg)](https://pkg.go.dev/github.com/osauer/hyperserve/v2)
[![License: MIT](https://img.shields.io/github/license/osauer/hyperserve)](LICENSE)

HyperServe is a Go server library for services that people and AI agents both
use. One process serves your web pages, your JSON API and the
[MCP](https://modelcontextprotocol.io) tools that agents call, behind the same
authentication and the same shutdown. It is built on `net/http`: handlers are
ordinary `http.Handler` values and routes are `ServeMux` patterns.

If a service only needs routes and JSON, plain `net/http` is usually the
better choice. HyperServe does not provide an ORM, browser sessions,
identity-provider setup, or application authorization.

HyperServe is MIT-licensed open-source Go software published at pkg.go.dev/github.com/osauer/hyperserve/v2 and https://osauer.dev/hyperserve/.

## Quick start

HyperServe requires Go 1.27.4 or newer.

```sh
mkdir books && cd books
go mod init example.com/books
go get github.com/osauer/hyperserve/v2@v2.3.2
```

This example keeps a small book list and offers one search two ways: as a
JSON endpoint for scripts and front ends, and as an MCP tool for agents. Save it
as `main.go`:

```go
package main

import (
    "context"
    "crypto/subtle"
    "encoding/json"
    "log"
    "net/http"
    "os"
    "os/signal"
    "strings"
    "syscall"

    "github.com/osauer/hyperserve/v2"
    "github.com/osauer/hyperserve/v2/auth"
    "github.com/osauer/hyperserve/v2/mcp"
)

type Book struct {
    Title  string `json:"title"`
    Author string `json:"author"`
}

var books = []Book{{"Dune", "Frank Herbert"}, {"Emma", "Jane Austen"}}

// search is the application. Both interfaces below call it.
func search(query string) []Book {
    found := []Book{}
    for _, b := range books {
        if strings.Contains(strings.ToLower(b.Title), strings.ToLower(query)) {
            found = append(found, b)
        }
    }
    return found
}

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    app, err := hyperserve.New(hyperserve.WithMCPSupport("books", "1.0.0"))
    if err != nil {
        log.Fatal(err)
    }

    // One token check guards the JSON API and the MCP endpoint alike.
    token := []byte(os.Getenv("BOOKS_TOKEN"))
    requireToken := auth.Require(auth.Bearer(auth.TokenVerifierFunc(
        // Return ErrUnauthenticated for a 401; a valid token needs Issuer and Subject.
        func(_ context.Context, got string) (auth.Principal, error) {
            if len(token) == 0 || subtle.ConstantTimeCompare([]byte(got), token) != 1 {
                return auth.Principal{}, auth.ErrUnauthenticated
            }
            return auth.Principal{Issuer: "books", Subject: "reader"}, nil
        })))
    app.UsePrefix("/api", requireToken)
    app.UsePrefix(app.Options().MCPEndpoint, requireToken) // "/mcp" by default

    // For scripts and front ends: GET /api/books?q=dune
    app.HandleFunc("GET /api/books", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(search(r.URL.Query().Get("q")))
    })

    // For AI agents: the same search as an MCP tool with a typed input.
    tool := mcp.NewTypedTool("search_books", "Find books by title.",
        func(_ context.Context, in struct {
            Query string `json:"query"`
        }) ([]Book, error) {
            return search(in.Query), nil
        })
    if err := app.RegisterMCPTool(tool); err != nil {
        log.Fatal(err)
    }

    if err := app.Run(ctx); err != nil {
        log.Fatal(err)
    }
}
```

Start it with a token of your choice and query the JSON endpoint:

```sh
BOOKS_TOKEN=s3cret go run .
curl -H 'Authorization: Bearer s3cret' 'http://localhost:8080/api/books?q=dune'
```

An MCP client pointed at `http://localhost:8080/mcp` with the same bearer
token finds the `search_books` tool; the [MCP guide](./docs/MCP_GUIDE.md#protocol)
shows the raw request. Without the token both endpoints answer `401`. The
discovery document at `/.well-known/mcp.json` lists tool names to anyone by
default; the guide shows how to restrict it. Ctrl+C or SIGTERM cancels the
context: HyperServe stops accepting connections and gives requests already in
progress up to 10 seconds to finish.

What the example gets without writing it:

- Connection timeouts: 10 seconds to read request headers, 30 seconds to read
  a request and to write a response, 120 seconds idle. A bare `http.Server`
  sets none.
- Panic recovery and request counts and timings around every handler, and a
  log line per request once you pass `WithLogLevel("INFO")`.
- An MCP endpoint that derives the tool's input schema from the Go struct,
  limits request bodies to 4 MiB and stops a tool call after 30 seconds.

What you can switch on when you need it:

- Server-Sent Events through `sse.Writer`, whose writes time out instead of
  hanging on a stalled client, and a WebSocket server and client.
- TLS with `WithTLS`: TLS 1.3 only, a post-quantum key exchange for clients
  that offer one, and startup refused for a weak certificate key.
- Browser security headers with `app.Use(hyperserve.SecureWeb(app.Options()))`:
  a content security policy, clickjacking and MIME-sniffing protection, and
  HSTS when TLS is on.
- Typed input with `BindJSON`, `BindQuery` and `Validate`. `BindJSON` accepts
  exactly one JSON value of at most 1 MiB and rejects unknown fields.
- Health, readiness and liveness endpoints on a separate port with
  `WithHealthServer`, and start-up work with `WithDeferredInit` during which
  other routes answer `503`.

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
go install github.com/osauer/hyperserve/v2/cmd/hyperserve-init@v2.3.2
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
