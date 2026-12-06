# auth

This example connects HyperServe's small authentication boundary to an OpenID
Connect provider. Use it when an API accepts bearer tokens from an identity
provider and handlers need only the issuer and subject.

```sh
cd examples/auth
export OIDC_ISSUER=https://accounts.example.com
export OIDC_CLIENT_ID=my-api-client
go run .
```

Call the protected endpoint with a token issued for that client; the response
shows the token's issuer and subject.

```sh
curl -H "Authorization: Bearer $ID_TOKEN" http://localhost:8090/api/me
```

Note: `OIDC_ISSUER` and `OIDC_CLIENT_ID` are required, and startup runs OIDC discovery against the issuer.

Note: This example verifies an OIDC ID token whose audience is `OIDC_CLIENT_ID`. Many providers issue a different access-token format for APIs.
