# Restrict access by token and certificate

To accept only tokens issued for your API, start with the [JWT example](security.md). The service fetches the test issuer's public key set (JWKS). Check these settings before upgrading to 1.2.

- `algorithm` now restricts the signature method. Match the issuer's algorithm using RS256/384/512, PS256/384/512, ES256/384/512 or EdDSA. Unsupported configuration can prevent startup. A token using another method returns 401.
- Scopes now match whole words in the space-separated `scope` claim. If a route requires `read`, a token granting only `read:all` returns 403.
- These options apply only to `type: jwks`. Omitting `issuer` and `audiences` leaves `iss` and `aud` respectively unrestricted. When set, the issuer must match exactly and at least one audience must match the configured list of nonempty values.
- `requireExpiration` defaults to false. The server checks `exp` when present and requires it when enabled. `clockSkewInSeconds` allows 0 to 300 seconds (default 0) of tolerance for expiration, validity start (`nbf`) and issue time (`iat`). Try a token issued for another audience and expect 401.

## Require a client certificate on every route

Mutual TLS (mTLS) verifies the client certificate before HTTP. Start with the [local hello.yaml example](/examples/hello.yaml). Save a copy as `mtls.yaml` at the project root. Add the blocks below, putting `mtls` inside the existing `api` while keeping `endpoints`.

```yaml
keys:
  - id: server-key
    privateRsaKeyDERBase64: "{{SERVER_KEY_B64}}"
tls:
  - id: listener
    type: pem
    certificateBase64: "{{SERVER_CERT_B64}}"
    caBase64: "{{CLIENT_CA_B64}}" # Only CAs trusted to issue client certificates
    keyId: server-key
api:
  mtls: {tlsId: listener}
```

Use test certificates. Export the three variables as single-line Base64. Supply the server RSA key in DER (PKCS#1 or PKCS#8), the server certificate for `localhost` in PEM and the trusted client certificate authorities in PEM. Optionally supply the server's intermediate chain in `intermediateBase64`. From the project root in Bash with Go 1.26, run this command.

```bash
PATH_FILE_CONFIG="$PWD/mtls.yaml" go run ./app/cmd
```

In a second terminal use the test server CA file, client certificate and client key. The first connection should fail and the second should return 200 with the greeting.

```bash
curl -i --cacert server-ca.pem https://localhost:9090/hello
curl -i --cacert server-ca.pem --cert client.pem --key client.key https://localhost:9090/hello
```

Without `api.mtls` the server keeps HTTP. Enabling it requires TLS 1.2 or later and a client certificate for the whole service, including `/hc` and anonymous routes. Adapt probes and proxies before deployment. A failed connection can indicate the wrong CA or a server name mismatch. The server trusts only configured client authorities. Stop with Ctrl+C and remove your copy of `mtls.yaml`.
