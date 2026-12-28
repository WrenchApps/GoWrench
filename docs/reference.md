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
| `actions[].runEvenIfFlowHasError` | Allows the action to run after a flow error. Cache hits and denied access still block execution. |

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
