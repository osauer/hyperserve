---
name: hyperserve-verify
description: Prove a HyperServe change works by running a real server or a fresh consumer module against it, sending one request that must fail, and showing both responses. Use before calling any handler, middleware, MCP, transport, lifecycle or public API change done; tests passing is not enough.
---

# Verify a HyperServe change

Tests prove the properties they exercise. This proves the change does what it
was meant to over a real socket, before anyone calls it done.

1. **Say what should now be different**: the route, header, status, JSON-RPC
   result or lifecycle event a client would see.

2. **Run it from this tree.**

   | Change | Run |
   | --- | --- |
   | Handlers, middleware, static files, headers | the example that uses it (`go run ./examples/<name>`, [examples](../../../examples/README.md)) and `curl -i` the route |
   | MCP over HTTP | `go run ./examples/mcp-basic`, then `curl -s -X POST http://127.0.0.1:8080/mcp -H 'Content-Type: application/json' -d '{"jsonrpc":"2.0","method":"tools/list","id":1}'` |
   | MCP over stdio | `go run ./examples/mcp-stdio` with one JSON-RPC line on stdin |
   | Lifecycle, shutdown, deferred init | `go run ./examples/deferred-init` or `hello-world`, then stop it with Ctrl+C and read the shutdown log |
   | Public API, docs or scaffold | a disposable consumer: `go run ./cmd/hyperserve-init --module=example.com/witness --out=/tmp/hsw --local-replace=$PWD [--with-mcp]`, then `go build ./...` and run it in `/tmp/hsw` |

3. **Send one request that must fail** and check the status and body: a
   malformed JSON-RPC body (expect HTTP 400 and code `-32700`), a wrong
   method or content type, an oversized body, a path outside a confined
   root, a missing token. A change that only works on the happy path is not
   verified.

4. **Show the evidence** in the report: each command and the response lines
   that prove the point, the failing case included. Stop any server you
   started.

5. **Published is separate.** A commit or tag does not prove a fresh
   `go get` retrieves it; check that after a release.
