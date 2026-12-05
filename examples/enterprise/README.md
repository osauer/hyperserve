# Restricted TLS policy

This advanced example enables TLS and asks HyperServe to restrict key exchange
to the mechanisms selected by `WithFIPSMode`.

The option is deliberately narrower than its historical name may suggest. It
does not select a FIPS-validated Go toolchain, constrain cryptography outside
TLS, or establish FIPS 140-3 compliance. It does not enable Encrypted Client
Hello.

## Run

Create a short-lived development certificate, then start the example from this
directory:

```sh
cd examples/enterprise
openssl req -x509 -newkey rsa:3072 -sha256 -nodes -days 1 \
  -subj '/CN=localhost' -keyout key.pem -out cert.pem
go run .
```

In another terminal:

```sh
curl -k https://localhost:8443/
curl http://localhost:9080/healthz/
openssl s_client -connect localhost:8443 -brief </dev/null
```

The last command prints the negotiated protocol and key exchange. With OpenSSL
3.5 or newer it reports TLS 1.3 and a hybrid group such as `X25519MLKEM768`.

The first command uses `-k` only because the development certificate is
self-signed. Production certificates still require normal hostname and trust
validation.

## What the option changes

HyperServe's TLS listener accepts TLS 1.3 only and refuses weak certificate
keys with or without the option. `WithFIPSMode` additionally limits key
exchange to the ML-KEM hybrids and the NIST curves, dropping plain X25519. See
the option's Go documentation before using it as one part of a regulated
deployment.
