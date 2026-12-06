# middleware-basics

This example shows the middleware split HyperServe is designed for: defaults
are installed once, while application policy is attached globally or to a
route prefix. Every route gets a custom header and security headers; only
`/api` is rate limited.

```sh
go run ./examples/middleware-basics
```

In another terminal:

```sh
curl -i http://localhost:8080/           # X-Example-Middleware: active
curl -i http://localhost:8080/api/crash  # the deliberate panic becomes a 500
curl http://localhost:8080/stats         # requests counted so far
```
