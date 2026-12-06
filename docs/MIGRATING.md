# Upgrading to v2.3.0

**Breaking:** v2.3.0 needs Go 1.27.4 or newer, and its TLS listener refuses
TLS 1.2 clients and weak certificate keys. Read the next section before upgrading an application that
calls `WithTLS` or sets `tls` in configuration. To stay on the previous
behaviour, run `go get github.com/osauer/hyperserve/v2@v2.2.2`. That version
receives no further fixes and requires only Go 1.27.3; still build with Go
1.27.4 or newer for the net/http fix below.

Keep `github.com/osauer/hyperserve/v2` imports and update the dependency to
`v2.3.0`. No public Go API is removed or renamed.

## TLS listener and Go floor changes in v2.3.0

The TLS items apply to applications that call `WithTLS` or set `tls` in
configuration.
[ADR-0020](0020-tls-hardening.md) has the reasons.

- TLS 1.2 clients are refused. Check your clients first: Go 1.13 and
  OpenSSL 1.1.1 or newer speak TLS 1.3. Serve older clients through a
  TLS-terminating proxy.
- `Run` returns an error for an RSA certificate key below 2048 bits, an ECDSA
  key on a curve other than P-256, P-384 or P-521, or any other key type.
  Ed25519 and ML-DSA keys are accepted. The error starts with
  `TLS certificate <file>:` and names the key; reissue that certificate.
- `WithFIPSMode` now also permits the ML-KEM hybrid key exchanges and P-521.
- `Server.TLSKeyExchanges()` is new.

Every application, with or without TLS, now needs Go 1.27.4 or newer. It
fixes a net/http server crash
([GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859)).

## Two things that have not changed and are easy to get wrong

- `BindForm` calls `Request.ParseForm` only. For multipart fields, set a body
  limit and call `ParseMultipartForm` first.
- For a homepage next to MCP, register `app.GET("/{$}", handler)`, not
  `GET /`, which overlaps the MCP routes.

## Coming from older versions

The older guides are kept at the `v2.3.0` tag, not in this tree:

- From v2.0.x: [v2.1 migration](https://github.com/osauer/hyperserve/blob/v2.3.0/docs/MIGRATING_V2_1.md).
- From v1: [v2 migration](https://github.com/osauer/hyperserve/blob/v2.3.0/docs/MIGRATING_V2.md).

## Check your application

Test it through HyperServe with its own access middleware, one authenticated
stream, cancellation and shutdown. To try an unreleased checkout, use a
throwaway module with a `replace`; never edit a live consumer's dependency pin
for a library check.
