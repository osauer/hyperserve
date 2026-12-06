# Production

## Topology

The usual deployment terminates public TLS at a reverse proxy and reaches
HyperServe over a private hop. Keep the health listener private.

```text
clients -> reverse proxy -> HyperServe :8080
                         -> HyperServe :9080 (health, private)
```

```go
app, err := hyperserve.New(
	hyperserve.WithAddr("127.0.0.1:8080"),
	hyperserve.WithHealthServer(),
	hyperserve.WithHealthAddr("127.0.0.1:9080"),
)
```

Here the proxy owns the certificate. Do not also enable TLS on HyperServe.

## Shutdown

The application owns signals; HyperServe installs no signal handler. Cancel
the context passed to `Run` and it shuts down gracefully: the health listener,
MCP, shutdown hooks and the static and template directories it opened are
cleaned up, and an unexpected
serve error stays in the returned error chain. `Run` allows 10 seconds for
this, 5 of them for `WithOnShutdown` hooks.

- The context passed to `Run` is only a shutdown trigger. Its values are not
  copied into requests; handlers use `r.Context()`.
- Call `Shutdown(ctx)` instead when another component sets the deadline.
- Do not run one `Server` twice or reuse it after `Run` returns.

## Timeouts

`New` sets four connection timeouts:

| Timeout | Default | Limits |
|---|---|---|
| Read header | 10 s | reading the request line and headers |
| Read | 30 s | reading the whole request, body included |
| Write | 30 s | writing the response |
| Idle | 120 s | waiting for the next request on a kept-alive connection |

The write timeout starts when the request headers have been read, so time a
handler spends before it writes counts too. A response not finished 30
seconds after its request arrived is cut off: a large file to a slow client,
a long export, a stream you write yourself. An upload that takes longer than
30 seconds fails on the read timeout. `sse.Writer` and MCP streams set their
own deadline for each write; a handler can do the same with
`http.NewResponseController(w).SetWriteDeadline`.

To change the limits for the whole server, pass `WithTimeouts(read, write,
idle)`. Zero disables the read or write timeout; an idle timeout of zero uses
the read timeout. `WithTimeouts` leaves the 10-second header timeout alone.

## Behind a proxy

- **Bind so clients cannot bypass the proxy.** HyperServe has no general
  trusted-proxy list, and forwarding headers must never decide authentication.
- **Set `X-Forwarded-Proto` at the proxy.** MCP discovery uses it to build
  public URLs, since `r.TLS` is empty behind the proxy.
- **Preserve `Vary: Authorization`** on MCP discovery responses in any cache.
  If you cannot, use `mcp.DiscoveryCount` or `mcp.DiscoveryNone`, whose
  anonymous response names no tool or resource.
- **Do not buffer MCP responses.** `subscriptions/listen` streams; allow idle
  periods longer than its 30-second keepalive.

## Rate limiting

Create a gate with `ratelimit.New` and place it with `Use` or `UsePrefix`.
One gate is one quota: reuse it to share, call `New` again to isolate.
Mounting the same gate on overlapping prefixes charges a request once.

The default client identity is the connection's peer address. It never trusts
`X-Forwarded-For`. Behind a known proxy, opt in:

```go
clientKey, err := ratelimit.TrustedProxyClientKey(
	[]netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")})
// ...
gate, err := ratelimit.New(ratelimit.Config{
	RequestsPerSecond: 20,
	Burst:             40,
	ClientKey:         clientKey,
})
app.UsePrefix("/api", gate)
```

`TrustedProxyClientKey` reads `X-Forwarded-For` only when the immediate peer
is trusted, then walks the chain from the right to the first untrusted
address. A malformed header, a header from an untrusted peer or a chain of
only trusted addresses gets `400`. List every address the proxy connects from,
`::1` included, and have the proxy replace inbound forwarding headers.

The store is bounded: by default 10,000 clients, each kept at least 10
minutes and until its full burst could refill. At capacity a new client gets
`429`; existing clients are never evicted. There is no cleanup goroutine and
no `Close`.

The old root settings `rate_limit` and `burst`, and the variables
`HS_RATE_LIMIT` and `HS_BURST_LIMIT`, are retired and fail construction.
Deleting them does not keep throttling; move the policy into
`ratelimit.Config`.

## TLS

`WithTLS(certFile, keyFile)` makes the server listen with TLS on `:8443`
instead of the plaintext address; it does not serve both. Change the port with
the `tls_addr` configuration key. An empty argument keeps the path set by an
earlier option. See
[ADR-0020](0020-tls-hardening.md) for the reasons behind the rules below.

- **TLS 1.3 only.** TLS 1.2 clients are refused. If you must serve them,
  terminate TLS at a proxy, and note that their traffic has no post-quantum
  protection.
- **Hybrid post-quantum key exchange where the client supports it**
  (X25519MLKEM768 with current browsers and Go clients), so that traffic
  recorded today is not exposed by a later break of the classical half alone.
  Other TLS 1.3 clients negotiate a classical exchange.
- **Weak certificate keys stop startup.** `Run` refuses an RSA key below 2048
  bits and an elliptic curve other than P-256, P-384 or P-521. Ed25519 and
  ML-DSA keys are accepted. secp256k1, the Bitcoin and Ethereum curve, is not
  supported by Go's TLS and fails to load.
- **You can see which clients still use a classical key exchange.**
  `Server.TLSKeyExchanges()` returns the
  number of handshakes that used a post-quantum and a classical key exchange.
  The same counts are logged at shutdown at INFO level; the default level is
  WARN, so set `WithLogLevel("INFO")` to see them.

Choosing a certificate:

- Chrome has announced that from 15 March 2027 it intends to stop trusting
  certificate authorities whose keys use ECDSA P-256, and encourages moving
  server keys off P-256 as well
  ([Chrome Security Team, 3 December 2026](https://blog.google/security/keeping-https-connections-safe-in-chrome/)).
  Chrome asks for replacement certificate authorities that are CNSA 1.0
  compliant where possible; for ECDSA that means P-384, which HyperServe
  accepts. Inspect the whole chain, intermediates
  included:

  ```sh
  openssl crl2pkcs7 -nocrl -certfile chain.pem | openssl pkcs7 -print_certs -text -noout | grep -E 'Subject:|Public-Key|ASN1 OID'
  ```

- An ML-DSA (FIPS 204) certificate works once your certificate authority
  issues one. Go reads the private key in seed-only form:

  ```sh
  openssl pkey -in key.pem -provparam ml-dsa.output_formats=seed-only -out seed-key.pem
  ```

  Go's `crypto/mldsa` is unavailable under version 1.0.0 of the Go
  Cryptographic Module, so an ML-DSA certificate and that certified module do
  not combine.

`WithFIPSMode()` limits key exchange to the mechanisms Go's FIPS 140-3 policy
permits: the ML-KEM hybrids and the NIST curves, without plain X25519. It does
not restrict TLS 1.3 cipher suites or enable a validated crypto module, and it
does not make a deployment compliant. For approved algorithms throughout,
configure [Go FIPS mode](https://go.dev/doc/security/fips140) at build and
process startup. The US national-security profile CNSA 2.0 asks for larger
parameters than these defaults, and HyperServe does not configure it.

Security headers are not automatic. If a proxy terminates TLS, set HSTS
there. If HyperServe does, `SecureWeb(app.Options())` sends HSTS for two years
for this host only (`max-age=63072000`); v2.3.0 and earlier also sent
`includeSubDomains; preload`. To cover subdomains or join the
browsers' preload list, register your own middleware after `SecureWeb` that
sets `Strict-Transport-Security: max-age=63072000; includeSubDomains; preload`,
but only if every subdomain serves HTTPS: browsers enforce it for two years.

## Health and readiness

`WithHealthServer()` starts a separate listener:

| Path | `200` means | `503` means |
|---|---|---|
| `/livez/` | the server is running | it has not started or shutdown has begun |
| `/readyz/` | the application is ready for traffic | startup work is incomplete or shutdown has begun |
| `/healthz/` | the same as `/livez/` | the same as `/livez/` |

Point a liveness probe at `/livez/` and a readiness probe at `/readyz/`.
`/healthz/` is kept for tools that expect that name.

`WithDeferredInit` runs slow startup work while that listener answers.
`WithOnReady` hooks run after it, or right after the listener starts when
there is no deferred work (in v2.3.0 and earlier they ran only with
`WithDeferredInit`). Until they all succeed, `/readyz/` and all
application routes return `503`. By default the server stops if one of them
fails.

## MCP

Protect `/mcp` like any privileged API; see the [MCP guide](./MCP_GUIDE.md).

- Discovery modes, including `mcp.DiscoveryAuthenticated`, change what is
  listed. They are not access control.
- A browser request must come from the same scheme, host and port unless
  `WithMCPOriginValidator` allows it. Behind a TLS-terminating proxy the
  schemes differ, so browsers need that validator. Origin validation is not
  authentication.
- `/.well-known/mcp.json` lists tool and resource names to anyone by default.
  Choose a `WithMCPDiscoveryPolicy`.
- Never use `MCPDev()` in production: it exposes server status, routes,
  middleware layout and logs. `MCPObservability()` is the read-only
  alternative and still needs endpoint authorization.
- Built-in tools need a blank import of `mcp/builtin` and
  `WithMCPBuiltinTools(true)`, and file tools need `WithMCPFileToolRoot`;
  there is no unrestricted fallback. There is no built-in outbound HTTP tool.
  Register a narrowly allow-listed one if you need it.
- The old routed-SSE transport is deprecated and off. If you enable it for an
  existing client, never log `X-SSE-Binding`: the token is a credential.

## Static files and logging

`WithStaticDir` plus `app.HandleStatic("/static/")` serves one directory and
nothing outside it. A missing root fails registration, so handle that error.
Only GET and HEAD are served.

`WithLogger` sets the `log/slog` logger for one server and its MCP handler; it
does not replace `slog.Default()`, and net/http's own errors, such as failed
TLS handshakes, still go to the standard `log` package. Request IDs are
application middleware.
