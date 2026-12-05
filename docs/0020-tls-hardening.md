# ADR-0020: TLS 1.3 only, post-quantum key exchange and a certificate key check

Status: Accepted

Decision: Oliver, 2026-12-05 07:38 CET, after a review of HyperServe against
that week's guidance: fix `WithFIPSMode`, check certificate keys at startup,
and apply the review's other hardening recommendations to the framework, its
examples and its documents.

## Context

On 2 December 2026 ONCD, NSA and CISA said that recent advances in
cryptanalysis pose no immediate and widespread threat to deployed
cryptography; their statement names no algorithm. The same day eight
technology companies urged moving to the NIST post-quantum standards as soon
as possible. On 3 December NIST said it will soon release a revised, more
aggressive schedule for retiring quantum-vulnerable algorithms, and Chrome
said it intends to stop trusting ECDSA P-256 certificate-authority keys on 15
March 2027. The NSA advisory behind the agency statement could not be read
for this review. No source read reports a break of RSA or elliptic curves. A
hybrid key exchange holds if either its classical or its ML-KEM half holds.

A handshake run against the server at `cef2b1b` on Go 1.27.3 found:

- `WithFIPSMode` pinned P-256 and P-384 and so negotiated a classical key
  exchange with every client, although Go's FIPS 140-3 TLS policy permits the
  ML-KEM hybrids. The option named for compliance had the weaker protection.
- TLS 1.2 was accepted. It has no post-quantum key exchange and cannot carry
  an ML-DSA certificate.
- An RSA-1024 certificate was served. A P-224 certificate let the server
  start and then failed every handshake.
- Nothing recorded which clients still negotiated a classical exchange.

## Decision

1. The direct TLS listener offers TLS 1.3 only. There is no option to restore
   TLS 1.2: a search of the owner's own projects found none that enables the
   listener, and a TLS-terminating proxy serves a TLS 1.2 client. Go selects the cipher suites.
2. `WithFIPSMode` means Go's default key exchanges without plain X25519:
   X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024, P-256, P-384 and
   P-521. Each is in the list of Go's FIPS 140-3 TLS policy (crypto/tls
   `defaults_fips140.go` at Go 1.27). That list also has pure MLKEM1024,
   which Go leaves off by default and HyperServe does not add.
3. `Run` refuses a leaf certificate key that is RSA below 2048 bits, an
   elliptic curve other than P-256, P-384 or P-521, or an unknown type.
   Ed25519 and ML-DSA are accepted. The 2048-bit floor and the curve set are
   the certificate rule of Go's FIPS 140-3 TLS policy, not a HyperServe
   tunable.
4. `Server.TLSKeyExchanges()` returns the count of post-quantum and classical
   handshakes, and shutdown logs both. An operator needs these to see which
   clients a later post-quantum requirement would turn away. No such
   requirement is added now.

HyperServe adds no warning about P-256 certificate authorities and makes no
claim of compliance or quantum safety. Certificate choice stays with the
operator and is covered in the [production guide](PRODUCTION.md).

## Consequences

What still bounds risk after removing the TLS 1.2 cipher list: TLS 1.3 permits
only AEAD suites, and Go's FIPS mode narrows them further when the application
enables it.

Refusing TLS 1.2 and weak keys changes documented behaviour
([Architecture](../ARCHITECTURE.md) said "1.2 or newer"). Under
[API stability](API_STABILITY.md) that calls for a major version unless the
owner releases it as a security correction. The release number is the owner's
decision at release time; [upgrade notes](MIGRATING.md) carry the migration
steps either way.

Released as `v2.3.0`, a security correction within the v2 line (owner's
decision, 2026-12-05 12:52 CET).

The curve list tracks one Go release and must be compared with the toolchain's
list when the Go floor moves.

## Evidence

Tests that failed at `cef2b1b` and pass with this change: a current client
negotiates a hybrid in default and FIPS mode, a P-256-only client still
connects, an X25519-only client is refused only in FIPS mode, a TLS 1.2 client
is refused, handshakes including a resumed one are counted, RSA-1024
and P-224 certificates stop `Run`, and RSA-2048, P-256 and ML-DSA-65
certificates start. Interoperability with browsers and with a certificate
authority's ML-DSA chain is proven by the first real deployment, not here.
