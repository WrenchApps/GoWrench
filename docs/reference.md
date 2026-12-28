# YAML and environment

This reference covers HTTP endpoints and simulated responses. See the [complete example](quick-start.md).

## Service and routing

| Field | Usage |
| --- | --- |
| `service.name` | Service name. Required. |
| `service.version` | Service version string. Required. |
| `api.endpoints[].route` | Use a lowercase path starting with / because incoming paths are lowercased. |
| `method` | For regular routes use get, post, put, patch or delete. |
| `actionId` | ID of one action. |
| `flowActionId` | Ordered list of IDs instead of actionId. |
| `isProxy` | When true, omit method and point actionId to an httpRequest action. |
| `actions[].id` | Unique identifier referenced by the endpoint. |
| `actions[].type` | Use httpRequestMock for a simulated response. |
| `actions[].runEvenIfFlowHasError` | Allows recovery after an action error. Cache hits, access denial and rejection by the GoWrench rate limiter still block execution. |

When the configured rate limit is exceeded, GoWrench returns HTTP 429 with `Retry-After` in seconds and the plain text body `rate limit exceeded`. This happens before idempotency lookup and applies to both `actionId` and `flowActionId`. An upstream HTTP error can still trigger a recovery action.

## httpRequestMock

Place these fields under `actions[].http.mock`. Omit `http.request` for this action type.

| Field | Usage |
| --- | --- |
| `contentType` | Omit to keep the current media type. |
| `body` | Text used as the body when mirrorBody is disabled. |
| `mirrorBody` | Set true to keep the current body and ignore body. |
| `statusCode` | Required for every mock, including mirrorBody. Use 200 or an expression resolving to a valid HTTP status, such as `"{{wrenchContext.response.httpStatusCode}}"` to retain the current status. |
| `headers` | Map of strings replacing the current response headers. |

## Startup

| Variable | Effect |
| --- | --- |
| `PORT` | Listening port, default 9090. |
| `PATH_FILE_CONFIG` | One path or comma-separated paths. |
| `PATH_FOLDER_CONFIG` | Directory scanned recursively. Keep only manifest files there. |

Choose one config source. If both variables are empty, the process looks for `../../configApp.yaml` relative to its working directory. For Docker, provide a path inside the container.

To inject a service name, set `service.name` to `"{{SERVICE_NAME}}"` and add `-e SERVICE_NAME=demo` before the image name in the Docker command. Replacement occurs before YAML parsing.

## Idempotency for long operations

Under `idemps`, `ttlInSeconds` controls how long Redis keeps the response after processing.
For example, `ttlInSeconds: 300` retains the response for five minutes. Existing YAML needs no changes.

The processing lock lasts 20 seconds and renews every third of that interval while the action runs.
A competing request with the same key receives the cached response if available, or HTTP 409
if it exhausts its attempts while the lock is busy.

If renewal fails, the action can finish and its response is not cached. A stale owner cannot
overwrite an existing receipt. On Redis Cluster, ownership verification and conditional storage
use separate commands to preserve keys in different slots. For irreversible operations, check
the order identity at the destination too. A Redis outage or lost response can allow another execution.

### Lost upstream response

For an endpoint with `idempId: orders` and an existing Redis connection named `cache`, use a stable, unique order ID.

```yaml
idemps:
  - id: orders
    redisConnectionId: cache
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 300
    unknownResultTtlInSeconds: 60
```

If transmission has started and the response is lost, the first request receives 502. Once Redis stores the conflict, retries on the same route and key receive 409 (`Upstream result unknown`) for 60 seconds without calling the destination. A complete 503 allows an immediate retry. Omit the option or set it to zero to keep only the remaining processing lock. Negative values are invalid. A short window can expire sooner than the original lock.

If the destination supports deduplication, add this mapping under `http.request` in the action.

```yaml
headers:
  Idempotency-Key: "{{wrenchContext.request.headers.X-Order}}"
```

Check the order at the destination before retrying. Expiration, lost lock ownership or a Redis outage can allow duplicate effects.

### Tenant-scoped idempotency

For a JWKS-protected route with `idempId: orders` and Redis connection `cache`, select a string claim identifying the tenant.

```yaml
idemps:
  - id: orders
    redisConnectionId: cache
    scope: "{{wrenchContext.request.token.claims.tenant}}"
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 300
```

Locks, responses and temporary conflicts are separated by service, route, method, tenant and key. Two tenants can submit the same order number. Only retries within the same tenant replay a response. Use a narrower scope for user-private responses.

`scope` requires one claim or header expression. Claims require JWKS and disallow anonymous endpoints. Alternatively, `scope: "{{wrenchContext.request.headers.X-Tenant}}"` is safe only if a trusted gateway authenticates the tenant, overwrites the header and prevents direct access. The option does not authenticate clients.

With `scope`, both values must be nonblank strings. Missing or blank values and repeated direct headers return 400 without running the action, even with `runEvenIfFlowHasError`. Prior authorization failures retain 401 or 403.

Omitting `scope` preserves legacy behavior, including possible cross-tenant replay with missing or identical keys. Enabling it uses a separate Redis namespace. Upgrade all replicas first, drain requests and reconcile outstanding orders before switching or rolling back. Apply the same isolation upstream.

## JWKS key rotation

Add authorization to the existing `api` block. Replace the example URL with the issuer endpoint.

```yaml
api:
  authorization:
    type: jwks
    jwksUrl: "https://issuer.example.invalid/keys"
    algorithm: RS256
    jwksRefreshIntervalInSeconds: 300
```

Each process caches keys per URL. Omitting the interval or setting it to zero selects 300 seconds. Negative values are invalid. Positive intervals require `type: jwks`.

- The first request that needs signature verification after expiry fetches the keys. Idle processes do not poll.
- An unknown `kid` can trigger an early fetch. Concurrent requests share the refresh. After that fetch or a failure, unknown-key retries wait up to 10 seconds or the configured interval, whichever is shorter.
- A successful refresh replaces the entire set. Both keys can validate tokens during overlap. A retired key may remain usable until the next refresh. Replacing key material under the same `kid` does not trigger an early fetch.
- Fetches time out after 5 seconds. During an issuer outage, known keys remain usable only until cache expiry. Without a valid key, protected routes return 401. A new request after the retry interval can restore service without restarting.

For planned rotations, publish the new key with a distinct `kid` before issuing tokens with it. Keep the previous key published while older tokens must remain usable.
