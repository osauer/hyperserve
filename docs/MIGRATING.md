# Upgrading to v2.3.0

**Breaking:** v2.3.0 needs Go 1.27.4 or newer. An application that serves TLS
itself, with `WithTLS` or `tls` in configuration, now refuses TLS 1.2 clients
and weak certificate keys. No public Go API is removed or renamed, and imports
stay `github.com/osauer/hyperserve/v2`.

## Upgrade

1. Build with Go 1.27.4 or newer (`go version`). Every application needs
   this, with or without TLS: it fixes a net/http server crash
   ([GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859)).
2. Run `go get github.com/osauer/hyperserve/v2@v2.3.0`.
3. If HyperServe terminates TLS, check your certificate and your clients
   against the next section before you deploy. If a proxy terminates TLS,
   nothing else changes for you.

## TLS changes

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

If you cannot upgrade yet, run
`go get github.com/osauer/hyperserve/v2@v2.2.2`. That version receives no
further fixes and asks only for Go 1.27.3; build it with Go 1.27.4 or newer
anyway for the net/http fix. For clients that need TLS 1.2, the supported
route is a TLS-terminating proxy in front of v2.3.0.

## Two things that have not changed and are easy to get wrong

- `BindForm` calls `Request.ParseForm` only. For multipart fields, set a body
  limit and call `ParseMultipartForm` first.
- For a homepage next to MCP, register `app.GET("/{$}", handler)`, not
  `GET /`, which overlaps the MCP routes.

## Coming from older versions

The older guides are kept at the `v2.3.0` tag, not in this tree:

- From v2.0.x: [v2.1 migration](https://github.com/osauer/hyperserve/blob/v2.3.0/docs/MIGRATING_V2_1.md).
- From v1: [v2 migration](https://github.com/osauer/hyperserve/blob/v2.3.0/docs/MIGRATING_V2.md).
