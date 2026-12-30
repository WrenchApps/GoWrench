# Protect routes with reusable policies

## Local API key
Run [security-gateway.yaml](/examples/security-gateway.yaml) with a build of RC 1.2 using the [quick start](quick-start.md). This sample has a public test key. Replace it before deploying.

```yaml
service: {name: gateway, version: "1"}
apiKeys:
  - id: demo
    keyHash: "3a144c6d8b88728d4ac74c90e77c87f526b4c4df5c5cfbc51595b90070d4975b"
    scopes: [orders.read]
securityPolicies:
  - id: partner
    apiKey:
      ids: [demo]
      requiredScopes: [orders.read]
    removeHeaders: [X-User-Id]
    allowedPropagation: [X-Request-Id]
    responseHeaders:
      X-Content-Type-Options: nosniff
      X-Frame-Options: DENY
    maskTraceTags: [customer]
    audit: true
api:
  defaultSecurityPolicyId: partner
  endpoints:
    - {route: /orders, method: get, actionId: ok}
actions:
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: ok}
```

```bash
curl -i http://127.0.0.1:9090/orders
curl -i -H 'X-API-Key: local-demo-key' http://127.0.0.1:9090/orders
```

Expect 401 then 200 with `ok`. Both responses carry `X-Frame-Options: DENY` and `X-Content-Type-Options: nosniff`.

Set `api.defaultSecurityPolicyId` or select a replacement with `api.endpoints[].securityPolicyId`. Policies apply to configured endpoints, including anonymous ones. Anonymous skips only existing API authentication. Without either ID the old chain remains. Keep management endpoints behind your ingress. Lists merge across files. Duplicate or unresolved IDs block startup.

* Use unique `apiKeys[].id` and `keyHash` (hex SHA-256 of a high-entropy random key). Optional `expiresAt` is RFC3339. List both IDs in `apiKey.ids` during rotation, then remove the old one and restart. Send exactly one `X-API-Key`. The gateway removes it after verification. Missing, expired or invalid gives 401. All `requiredScopes` must appear in `scopes` or the result is 403.
* A selected policy drops prefixed propagation unless the target header is in `allowedPropagation`. `removeHeaders` removes incoming names and takes precedence. Explicit action mappings remain under operator control. Strip client identity headers before mapping trusted values.
* `responseHeaders` overrides action values even on denial. Supported names include the demo pair, Strict-Transport-Security, Content-Security-Policy, Referrer-Policy, Permissions-Policy, Cross-Origin-Opener-Policy, Cross-Origin-Resource-Policy and Cache-Control.
* `audit: true` writes policy, route template, method, status and consumer ID to the process log. It omits payloads and credentials. `maskTraceTags` replaces named custom trace attributes with `[REDACTED]` before expression evaluation. Existing sensitive tag exclusions take precedence. This does not scrub arbitrary application logs or modify bodies. Defaults are off.

## External systems
Select only the controls needed. The following policy combines all checks. Set the endpoint ID to `perimeter`, provide secrets and a [Redis connection named cache](/examples/policies.yaml). Configure [request limits](reference.md) before buffering bodies.

```yaml
securityPolicies:
  - id: perimeter
    trustedProxies: ["10.1.0.0/24"]
    allow: ["192.0.2.0/24"]
    deny: ["192.0.2.9/32"]
    allowedCountries: [BR, PT]
    introspection:
      url: https://identity.example.invalid/introspect
      clientId: gateway
      clientSecret: "{{INTROSPECTION_SECRET}}"
      requiredScopes: [orders.read]
    authorizationUrl: https://policy.example.invalid/v1/data/orders/allow
    wafUrl: https://inspection.example.invalid/check
    antiReplay:
      redisConnectionId: cache
      key: "{{REPLAY_KEY}}"
      windowSeconds: 60
```

1. Only socket peers within `trustedProxies` may supply X-Forwarded-For. They must supply it. The first untrusted hop from the right becomes the client. The gateway replaces that header and removes Forwarded, X-Real-IP and X-Country-Code. CIDRs support IPv4 and IPv6. Deny wins. Empty allow permits remaining addresses. Country filtering requires a trusted ingress that **overwrites** X-Country-Code with an uppercase two-letter GeoIP result. Missing country or disallowed address yields 403.
2. After API authentication, anti-replay requires X-Timestamp (Unix seconds within ±1–3600 configured seconds), X-Nonce (16–128 bytes, random per request) and X-Signature (hex HMAC-SHA256 with a dedicated secret of at least 32 bytes). Join timestamp, nonce, method, request URI including query and raw body with LF bytes. Redis SET NX retains a claim for twice the window plus one second. Invalid signatures give 401, reused nonces 409 and unavailable Redis 503. Use a fresh signature for retries even when a later check fails.
3. Introspection sends a single Bearer token as a form POST with client Basic authentication per [RFC 7662](https://www.rfc-editor.org/rfc/rfc7662). An inactive token returns 401, missing whole scopes 403. Use this for opaque tokens on routes without JWT validation.
4. Authorization and WAF adapters receive HTTPS POST JSON with `input` containing method, path, clientIp, consumerId and, after introspection, subject and scopes. The WAF also receives bodyBase64, rawQuery and contentType. Trust it with this data. Both require HTTP 200 and `{"result":true}` as in an OPA boolean decision. False yields 403. Each service has a 3-second timeout, no redirects and a 64 KiB response limit. Errors or missing decisions yield 503. Test with a denying policy and confirm zero backend requests.
5. Rate limiting precedes [schema validation](security-schemas.md), idempotency and actions. A policy or schema disables direct upload buffering optimizations. See [identity](security-identity.md) and [outbound restrictions](security-outbound.md).
