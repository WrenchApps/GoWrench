# Authentication and access

`api.authorization` checks incoming callers. `tokenCredentials` configures the identity GoWrench uses when calling another service. Setting one does not enable the other.

## JWT · jwt.yaml

Protect `/private` with a signed JSON Web Token (JWT). Replace `jwksUrl` with the public key set URL of your test issuer and match `issuer`, `audiences` and `algorithm` to the tokens it issues. Only routes marked `enableAnonymous: true` bypass this check.

```yaml
service: {name: private, version: "1"}
api:
  authorization:
    type: jwks
    jwksUrl: https://issuer.example.invalid/keys
    algorithm: RS256
    issuer: https://issuer.example.invalid
    audiences: [orders]
    requireExpiration: true
    clockSkewInSeconds: 30
  endpoints:
    - {route: /private, method: get, actionId: ok}
    - {route: /public, method: get, actionId: ok, enableAnonymous: true}
actions:
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: ok}
```

```bash
curl -i http://127.0.0.1:9090/public
curl -i http://127.0.0.1:9090/private
curl -i -H "Authorization: Bearer $TOKEN" http://127.0.0.1:9090/private
```

In Bash, set `TOKEN` to a valid test token for the configured issuer. Expect 200, 401 and 200. A route with `roles`, `scopes` or `claims` may return 403 for a valid token with insufficient permissions. Review [JWT migration and mutual TLS](security-identity.md) before upgrading.

## HMAC · hmac.yaml

```yaml
service: {name: private, version: "1"}
api:
  authorization:
    type: hmac
    algorithm: SHA-256
    key: "{{WEBHOOK_KEY}}"
    signatureRef: "{{wrenchContext.request.headers.X-Signature}}"
    concatenateFields: ["{{bodyContext.currentBody}}"]
  endpoints:
    - {route: /webhook, method: post, actionId: ok}
actions:
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: ok}
```

Inject `WEBHOOK_KEY` through the environment. The verifier joins the listed fields in order without separators and compares the lowercase hexadecimal HMAC with `X-Signature`. Here the body must match byte for byte. An invalid signature yields 401.

## Outbound credentials · outbound.yaml

```yaml
service: {name: gateway, version: "1"}
tokenCredentials:
  - id: catalog
    type: client_credentials
    authEndpoint: https://issuer.example.invalid/token
    clientCredential:
      clientId: "{{CATALOG_ID}}"
      clientSecret: "{{CATALOG_SECRET}}"
api:
  endpoints:
    - {route: /catalog, method: get, actionId: fetch}
actions:
  - id: fetch
    type: httpRequest
    http:
      request:
        method: get
        tokenCredentialId: catalog
        url: https://catalog.example.invalid/items
        headers:
          X-Request-ID: "{{wrenchContext.request.headers.X-Request-ID}}"
```

Replace both URLs and inject `CATALOG_ID` and `CATALOG_SECRET`. The `tokenCredentialId` must reference an existing credential. For `basic` set `basic.username` and `basic.password`. For `custom_authentication` configure `custom.method`, response mapping and `forceReload`, for example `15m`. Check `/hc` after the first acquisition.

[Key rotation and TLS](reference.md)
