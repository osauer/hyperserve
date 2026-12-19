# Upgrading to v2.3.3

From v2.3.2: use Go 1.27.5 or newer and run
`go get github.com/osauer/hyperserve/v2@v2.3.3`. No public Go API changes.
The one behaviour change: an MCP request without Streamable HTTP headers
whose body is not JSON gets HTTP 400 instead of 500. Imports stay
`github.com/osauer/hyperserve/v2`.

Coming from v2.3.0, v2.3.1 changed two defaults, described next. Coming from
v2.2.x, also read [From v2.2.x](#from-v22x) below: v2.3 refuses TLS 1.2.

## Changes in v2.3.1

[ADR-0021](0021-hsts-ready-hooks-health.md) has the reasons.

- **HSTS covers this host only.** With TLS on, `SecureWeb` sends
  `Strict-Transport-Security: max-age=63072000`. v2.3.0 and earlier also sent
  `includeSubDomains; preload`, which forces every subdomain onto HTTPS and
  lets anyone submit the domain to the list built into browsers. A browser
  that saw the old header keeps applying it to subdomains until it visits
  again and receives the new one. If your domain is on that list, or every
  subdomain serves HTTPS and you want the old value, set it in middleware
  registered after `SecureWeb`; middleware registered before it is
  overwritten:

  ```go
  app.Use(hyperserve.SecureWeb(app.Options()))
  app.Use(func(next http.Handler) http.Handler {
      return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
          w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")
          next.ServeHTTP(w, r)
      })
  })
  ```

- **`WithOnReady` hooks run without `WithDeferredInit`.** Before, they ran
  only when `WithDeferredInit` was also set and were otherwise skipped
  without a word. Now `Run` runs them after the listener starts. Until they
  succeed, application routes and `/readyz/` answer `503`, and a hook that
  fails stops the server. With `WithDeferredInitStopOnFailure(false)` the
  server keeps running instead but answers `503` until it is restarted. If
  you set hooks that never ran, check that they are safe to run before you
  upgrade. Hooks run only under `Run`: an application that serves
  `app.Handler()` from its own `http.Server` still never runs them.

## From v2.2.x

**Breaking:** v2.3.3 needs Go 1.27.5 or newer. An application that serves TLS
itself, with `WithTLS` or `tls` in configuration, refuses TLS 1.2 clients and
weak certificate keys.

1. Build with Go 1.27.5 or newer (`go version`). Every application needs
   this, with or without TLS: it fixes a net/http server crash
   ([GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859)) and two CPU
   exhaustion defects ([GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051),
   [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052)).
2. Run `go get github.com/osauer/hyperserve/v2@v2.3.3`.
3. If HyperServe terminates TLS, check your certificate and your clients
   against the next section before you deploy. If a proxy terminates TLS,
   nothing else changes for you.

## TLS changes in v2.3

[ADR-0020](0020-tls-hardening.md) has the reasons.

- **TLS 1.2 clients are refused.** Go 1.13 and newer, OpenSSL 1.1.1 and
  newer, Java 11 and newer, Android 10 and newer and current browsers speak
  TLS 1.3. The built-in TLS of Windows 10 and Windows Server 2019, which .NET
  and PowerShell use there, does not. Serve such clients through a
  TLS-terminating proxy.
- **Weak certificate keys stop startup.** `Run` returns an error for an RSA
  key below 2048 bits, an ECDSA key on a curve other than P-256, P-384 or
  P-521, or any key type other than RSA, ECDSA, Ed25519 and ML-DSA. The error
  starts with `TLS certificate <file>:` and names the key; a key Go cannot
  read at all, such as secp256k1, fails earlier with `load TLS certificate:`.
  Check a certificate before deploying:

  ```sh
  openssl x509 -in cert.pem -noout -text | grep -E 'Public-Key|ASN1 OID|NIST CURVE'
  ```

- **`WithFIPSMode` now also permits** the ML-KEM hybrid key exchanges and
  P-521.
- **`Server.TLSKeyExchanges()` is new.** It counts handshakes that used a
  post-quantum key exchange and handshakes that used a classical one, so you
  can see how many clients still use a classical key exchange.

## Check after deploying

With OpenSSL 3.5 or newer (check `openssl version`; the `/usr/bin/openssl`
that ships with macOS is LibreSSL):

```sh
openssl s_client -connect example.com:8443 -tls1_3 </dev/null | grep 'Negotiated TLS1.3 group'
openssl s_client -connect example.com:8443 -tls1_2 </dev/null
```

The first names the key exchange; `X25519MLKEM768` is a post-quantum one.
The second must fail with `alert protocol version`. A refused client shows
up on standard error, from Go's net/http logger rather than your `slog`
output:

```text
http: TLS handshake error from 203.0.113.7:51234: tls: client offered only unsupported versions: [303 302 301]
```

## Staying on v2.2.2

If you cannot move to v2.3 yet, run
`go get github.com/osauer/hyperserve/v2@v2.2.2`. That version receives no
further fixes and asks only for Go 1.27.3; build it with Go 1.27.5 or newer
anyway for the net/http fixes. For clients that need TLS 1.2, the supported
route is a TLS-terminating proxy in front of v2.3.1.

## Two things that have not changed and are easy to get wrong

- `BindForm` calls `Request.ParseForm` only. For multipart fields, set a body
  limit and call `ParseMultipartForm` first.
- For a homepage next to MCP, register `app.GET("/{$}", handler)`, not
  `GET /`, which overlaps the MCP routes.

## Coming from older versions

The older guides are kept at the `v2.3.0` tag, not in this tree:

- From v2.0.x: [v2.1 migration](https://github.com/osauer/hyperserve/blob/v2.3.0/docs/MIGRATING_V2_1.md).
- From v1: [v2 migration](https://github.com/osauer/hyperserve/blob/v2.3.0/docs/MIGRATING_V2.md).
