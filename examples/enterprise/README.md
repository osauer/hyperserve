# enterprise

This example enables TLS and asks HyperServe to restrict key exchange to the
mechanisms selected by `WithFIPSMode`.

```sh
cd examples/enterprise
openssl req -x509 -newkey rsa:3072 -sha256 -nodes -days 1 \
  -subj '/CN=localhost' -keyout key.pem -out cert.pem
go run .
```

In another terminal:

```sh
openssl s_client -connect localhost:8443 -brief </dev/null
```

With OpenSSL 3.5 or newer it reports TLS 1.3 and `X25519MLKEM768`.

Note: `WithFIPSMode` restricts key exchange. It does not make the application FIPS 140-3 compliant.
