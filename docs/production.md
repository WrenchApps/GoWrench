# Production guide

Use `production.yaml` as a starting point for outbound calls. The durations and sizes are examples. Replace both placeholder origins, configure [incoming authentication](security.md) and tune limits to your workload.

```yaml
service:
  name: gateway
  version: "1"
  requireTLSVerification: true
  hideBodyLogs: true
  http:
    readHeaderTimeout: 5s
    readTimeout: 20s
    requestTimeout: 10s
    writeTimeout: 25s
    idleTimeout: 60s
    maxRequestBodySize: 1MiB
    maxResponseBodySize: 4MiB
  otel:
    enable: true
    collectorUrl: https://collector.example.invalid:4318
api:
  endpoints:
    - {route: /catalog, method: get, actionId: fetch}
actions:
  - id: fetch
    type: httpRequest
    http:
      request:
        method: get
        url: https://catalog.example.invalid/items
        circuitBreaker:
          enabled: true
          failureThreshold: 5
          openTimeout: 30s
          halfOpenRequests: 2
        headers:
          X-Request-ID: "{{wrenchContext.request.headers.X-Request-ID}}"
```

## Before serving traffic

1. **TLS** — Use HTTPS for the upstream and collector. `requireTLSVerification` rejects `insecure: true` exceptions. Configure inbound TLS at your infrastructure’s termination point.
2. **HTTP** — Test route limits, timeouts and large responses. An open circuit suspends calls until the probe window. See the [reference](reference.md) for 503 and partial failure handling.
3. **OpenTelemetry** — Supply the OTLP origin without a path. Check traces, metrics and logs at the collector after a request. Keep personal data out of tags and secrets out of logs.
4. **Health** — Check health and a real route. If `/hc` returns 500, investigate the category before routing traffic.

```bash
curl -i http://127.0.0.1:9090/hc
curl -i http://127.0.0.1:9090/catalog
```

## Release and rollback

Keep the image version and previous manifest together. Update one replica and compare latency, errors and responses with the previous version. If behavior regresses, remove the replica from traffic and restore the previous pair. SIGTERM starts draining. Give the orchestrator longer than `SHUTDOWN_TIMEOUT_SECONDS` (default 30 s). Verify outcomes at the destination before retrying writes.

[Troubleshooting](troubleshooting.md)
