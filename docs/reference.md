# YAML and environment

## 1.2 acceptance testing

Review [gateway policies](security-gateway.md), [schemas](security-schemas.md), [outbound HTTP](security-outbound.md) and [identity](security-identity.md). Before upgrading, match the JWT algorithm to the issuer and review whole scopes. Previously accepted mismatched methods or partial scopes will be rejected. Adjust Helm probes including /hc when enabling mTLS. Policies and schemas are optional.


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
| `flow` | Ordered steps with decisions and parallel groups. See [flows and decisions](flow.md). Use instead of `actionId` or `flowActionId`. |
`responseSchemaId` | string | Optional [response schema](security-schemas.md) ID.
`projectResponse` | boolean | Drop extra fields before validation. Requires `responseSchemaId`. Default `false`.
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
| `statusCode` | Required unless `mirrorBody: true`. Omit to keep the current status (initially 200). An explicit number or expression takes precedence. |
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

## DynamoDB

Set `type: dynamodb` and use `tableId` to reference a table configured in `connections.dynamodb.tables`. In this example, `events` has a string partition key `owner` and a string sort key `date`. Protect the query route with JWKS and a `tenant` claim.

```yaml
actions:
  - id: createEvent
    type: dynamodb
    dynamodb: {tableId: events, command: create}
  - id: listEvents
    type: dynamodb
    dynamodb:
      tableId: events
      command: list
      key:
        partitionKeyValue: "{{wrenchContext.request.token.claims.tenant}}"
```

To write an item, send a JSON object such as `{"owner":"A","date":"2026-01-02","state":"new"}`. Authorize the operation and bind the owner to the verified identity before writing. The list action key does not restrict writes.

| Command | Behavior |
|---|---|
| `create` | Creates and returns the document with 201. An existing full key returns 409. |
| `update` | Replaces the entire document and returns 200. A missing item returns 404. |
| `createOrUpdate` | Creates or replaces the entire document and returns 200. |
| `get` | Reads by full key with strong consistency. Returns the document with 200 or 404 if missing. |
| `delete` | Deletes by full key. Returns `{}` with 200 or 404 if missing. |
| `list` | Returns one eventually consistent page with 200. |

Writes use the body selected by `body.use` or the current body. Include all table keys. Replacement drops omitted fields. For `get` and `delete` set `key.partitionKeyValue` and, for composite keys, `key.sortKeyValue`. Invalid input or keys return 400.

### Listing

With `key.partitionKeyValue`, the action uses Query to restrict results to the specified partition. A missing value returns 400. Omit `sortKeyValue` for list.

**Without `key`, `list` uses Scan and may return data from every tenant.** Review authorization and permissions before enabling existing routes that previously returned 500.

Send `{}` or an empty body for a page of up to 100 items. To set the page size send `{"limit":1}`. Accepted values range from 1 to 100. A response looks like `{"items":[{"owner":"A","date":"01"}],"nextKey":{"owner":"A","date":"01"}}`. Copy the full `nextKey` into `startKey` in the next request, for example `{"limit":1,"startKey":{"owner":"A","date":"01"}}`. Stop when `nextKey` is absent. An empty result returns `{"items":[]}`. Use string or numeric keys.

## Graceful shutdown

SIGTERM and SIGINT stop new connections and wait for active requests. The default deadline is 30 seconds. Set `SHUTDOWN_TIMEOUT_SECONDS` to a positive integer. Remaining connections are closed at the deadline. Allow a longer termination window in the orchestrator.

## HTTP cancellation

Client cancellation interrupts the in-flight HTTP call in proxy routes and `httpRequest` actions. The chain retains its context to finalize idempotency. Cancellation cannot undo an operation already committed upstream.

## Health check

`/hc` returns 200 on the first probe after the last error clears. Each request checks the manifest and recorded connection, key and credential errors. Credential refresh publishes errors after each cycle (two minutes between cycles). Probes do not reconnect services.

## Math precision

Maps with `math` preserve large integers and keep exact fractions until the step ends. For example, `0.1 * 3` yields `0.3`. Only repeating results are rounded to 16 decimal places. Operands accept up to 4096 characters and three exponent digits. Division by zero or an invalid operand returns HTTP 500.

## Time zones

`format.date` and `parse.toDate` convert RFC3339 timestamps with offsets to UTC. For example, `2024-03-01T00:15:00+02:00` becomes `29/02/2024` with `dd/MM/yyyy`. Dates without a zone still accept the previous formats.

## HTTP limits

[Complete example](examples/http-limits.yaml). All `service.http` options are optional. Omit them to keep the previous behavior. Use positive durations such as `500ms` or `15s` and positive integer sizes in bytes or with `B`, `KB`, `MB`, `GB`, `KiB`, `MiB` or `GiB`. MB means 1,000,000 bytes. Invalid values stop startup.

| Option | Scope |
| --- | --- |
| `readHeaderTimeout` | Read request headers. Defaults to `readTimeout`. |
| `readTimeout` | Read the entire request, including the body. |
| `writeTimeout` | Server write deadline. Allow time for all actions. |
| `idleTimeout` | Wait for the next keep-alive request. Defaults to `readTimeout`. |
| `requestTimeout` | Per outbound HTTP call including reading the response. A timeout in a proxy or HTTP action produces 504. |
| `maxRequestBodySize` | Reject larger requests with 413 before actions. Other body read failures return 500. |
| `maxResponseBodySize` | A larger upstream HTTP response produces 502. Partial content is discarded. |

An endpoint can override either size under `api.endpoints[].http`. Other fields inherit service settings. Exact sizes pass. Global outbound limits also apply to token credential requests. The response limit applies to upstream reads, not to generated or transformed bodies. Server deadlines may close connections. They do not guarantee an HTTP error response.

## HTTP security and migration

Starting with GW-21, builds require Go 1.26 or later. Docker build images and scripts include this change. Prebuilt binaries do not require a Go installation.

```yaml
service:
  name: example
  version: "1"
  requireTLSVerification: true
  otel:
    enable: true
    collectorUrl: https://otel.example.org:4318
    traceTags:
      environment: staging
```

- `service.requireTLSVerification: true` rejects `insecure: true` under `http.request` and `tokenCredentials` before startup. This policy also requires an explicit HTTPS origin for an enabled OTLP collector. Without the policy, explicit exceptions still work with a warning. Certificate verification remains on by default. This setting does not upgrade HTTP to HTTPS. Use HTTPS URLs and configure `caBase64` for private authorities. Invalid TLS profiles are unavailable.
- `collectorUrl` accepts an HTTP or HTTPS origin without credentials, path or query. Legacy `host:port` still uses HTTP with a warning. Exporters append `/v1/traces`, `/v1/metrics` or `/v1/logs`.
- `http.url` now carries only the origin. The HTTP client omits upstream error bodies from logs and traces even with `hideBodyLogs: false`. Application responses remain intact. Kafka, idempotency and rate limit keys are no longer span attributes. Review dashboards using those fields.
- `traceTags` skips objects, lists, direct header and URI references, and sensitive patterns such as tokens, passwords and cookies. Filters cannot identify all personal data or secrets in arbitrary fields. Configure only public values.
- `GET /hc` uses `Cache-Control: no-store`. Failures return HTTP 500 and categories instead of raw messages, for example `{"status":"unhealthy","errors":["connections","tls"]}`. Other categories are `configuration`, `credentials` and `keys`. Monitor HTTP status and avoid relying on previous message text. TLS loading failures now also affect health.

## Streaming proxy responses

Set `streamResponse: true` to start delivering a response while the upstream sends data. Requests are fully read and validated before forwarding. Remove the option or set it to `false` to restore buffered responses.

```yaml
service:
  name: download
  version: "1"
  http:
    maxRequestBodySize: 1MiB
    requestTimeout: 2m
api:
  endpoints:
    - route: /files
      isProxy: true
      streamResponse: true
      actionId: fetch
actions:
  - id: fetch
    type: httpRequest
    http:
      request:
        url: https://files.example.org
      response:
        mapResponseHeaders: [Content-Type]
```

- Requires `isProxy: true` and a single `httpRequest` action via `actionId`. Startup rejects `flowActionId`, `idempId`, `trigger`, `body`, `traceTags` or a global or local `maxResponseBodySize` in this combination. Keep buffering to enforce a response size limit.
- Configure response headers as for other routes. `requestTimeout` covers stream consumption. Adjust `writeTimeout` if configured. An upstream failure after headers have been sent aborts the response. Clients must treat incomplete reads as failures even with a 200 status.
- HTTP clients share up to 100 idle connections per TLS profile, up to 16 per host, for 90 seconds. These settings do not limit active requests.

## Resilience and HTTP circuit breaker

```yaml
service:
  name: orders
  version: "1"
  http:
    requestTimeout: 5s
api:
  endpoints:
    - {route: /orders, method: get, actionId: list}
actions:
  - id: list
    type: httpRequest
    http:
      request:
        method: get
        url: https://orders.example.org/orders
        circuitBreaker:
          enabled: true
          failureThreshold: 5
          openTimeout: 30s
          halfOpenRequests: 2
```

The breaker is off unless `enabled: true`. The three values shown are the defaults and must be positive. Each action owns its state within the process. Routes using the same action share the breaker, including computed destinations. Separate actions and replicas have independent breakers. Restarting the process resets state.

1. **Closed.** Five consecutive failures open the circuit. Transport failures, outbound timeouts, read errors and 5xx responses count. A 4xx indicates availability and resets the sequence. Caller cancellation is neutral.
2. **Open.** The action returns `503 Service Unavailable` without contacting the upstream. The breaker does not retry. A configured recovery action can change the final response.
3. **Half-open.** After 30 seconds the next two real requests probe the upstream. Further calls receive 503 until these finish. Two successes close the circuit. One failure restarts the interval. Cancellation releases a slot. Streaming probes last through the transfer. An error after sending headers cannot replace the delivered status.

Remove `circuitBreaker` or set `enabled: false` to disable. Configure `requestTimeout` to bound the wait for probes.

### Messaging and shutdown

SNS and Kafka receive the caller deadline and cancellation. A message may already have been delivered when a call is canceled. Avoid retrying without deduplication. Success statuses remain 202 (SNS), 200 (Kafka) and 204 (NATS without body preservation). Publication failures use 500 and stable messages `SNS publish failed`, `Kafka publish failed` or `NATS publish failed` without raw SDK errors. With Kafka or NATS body preservation, the message is stored as the action result. NATS now signals failures in that mode too.

SIGTERM and SIGINT cancel credential refresh. The server drains active requests before releasing connections and shutting down telemetry. All stages share `SHUTDOWN_TIMEOUT_SECONDS` (30 s by default). Cleanup may be incomplete if the deadline expires.

## Connection lifecycle

During sequential startup, replacing a Redis or NATS client under the same ID closes the previous client after the new connection succeeds. JetStream binds to the replacement. A failed connection attempt leaves the previous client available. This does not support live configuration reloads.

## Performance measurement

Run `go test -run "^$" -bench "Fallback|MapWrites|WriterLookup" -benchmem -benchtime=350ms -cpu=4 -count=5 ./tests/integration ./app/startup/connections` to measure expression fallbacks, map writes and concurrent Kafka writer cache lookups. The Kafka benchmark measures in-memory lookups without publishing messages. Compare medians in the same environment.

## Continuous quality

On PRs, pushes to main and Mondays at 04:17 UTC, `test` runs Go tests, govulncheck and Staticcheck. `local` runs `go test -race -shuffle=on -count=3 ./...` and fuzzing. External integrations run in the Docker matrix. Any diagnostic from `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 "-checks=inherit,SA9003" ./...` fails CI.

DynamoDB and NATS check cancellation before starting work. Client deadlines limit DynamoDB calls and JetStream acknowledgement waits (up to five seconds). Cancellation cannot undo an accepted message or write. Idempotency receipt storage remains independent of the HTTP connection.

The `benchmarks` summary compares five samples per revision on the same runner against the PR target, previous push SHA or first parent for scheduled and manual runs. Median increases above 10% in ns/op, B/op or allocs/op trigger warnings. Review the raw artifact (up to 90 days) and repeat measurements before concluding that performance regressed.

The weekly soak runs five users for 30 minutes. Select `soak` in Regression’s Run workflow or run `./tests/load/run.ps1 soak -SoakDuration 30m`. The local default is five minutes.
