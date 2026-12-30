# Limit where the gateway sends requests

Let `/catalog` fetch an item list from one approved destination. In this local demo a second route, `/items`, plays the upstream service. Both run inside one container, so you need no external server.

## Try the local catalog

Save this as `outbound-security.yaml`. The loopback exception lets the demo call its own HTTP server.

```yaml
service: {name: local-catalog, version: "1"}
outbound:
  allowedOrigins: ["http://127.0.0.1:9090"]
  allowedPrivateCIDRs: ["127.0.0.1/32"] # Local demo only
api:
  endpoints:
    - {route: /catalog, method: get, actionId: fetch}
    - {route: /items, method: get, actionId: sample}
actions:
  - id: fetch
    type: httpRequest
    http:
      request: {method: get, url: "http://127.0.0.1:9090/items"}
  - id: sample
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: application/json, body: '{"items":[]}'}
```

In Bash, from the same directory, set `IMAGE` to a GoWrench 1.2 candidate image that includes this feature. Use Docker with Linux containers and a free port 9090. Keep this terminal open.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/demo.yaml \
  -v "${PWD}/outbound-security.yaml:/demo.yaml:ro" "${IMAGE:?Set IMAGE first}"
```

In another terminal run `curl -i http://127.0.0.1:9090/catalog`. Expect HTTP 200 and `{"items":[]}`. Stop the container with Ctrl+C, remove the `allowedPrivateCIDRs` line, restart and repeat the request. Expect HTTP 502 because the destination resolves to loopback. Stop with Ctrl+C when done.

## Connect your own service

Replace the URL with your service endpoint, use HTTPS and list its exact origin. Remove the demo route, mock action and loopback exception. If a request returns 502, compare the scheme, hostname spelling and explicit port, then check the resolved addresses and any redirects.

- Omitting `outbound` preserves previous behavior. Defining it requires a nonempty `allowedOrigins` list. Each entry contains only HTTP or HTTPS scheme, host and optional port. No wildcard, path or trailing slash. All paths on those origins are permitted. Explicit and implicit ports are distinct.
- On every new connection the gateway checks the selected network address. Private and loopback addresses are denied unless included in `allowedPrivateCIDRs`, a list of network prefixes such as `10.1.2.0/24`. Only private or loopback prefixes are accepted. These exceptions apply to **every listed origin**, so keep them narrow. Link-local addresses remain blocked.
- URL credentials, `insecure: true` and following redirects are disallowed. A blocked attempt produces an upstream failure (502) in this example.
- The policy covers all `httpRequest` actions, including proxy and streaming routes. Token acquisition, key discovery and other integrations fall outside its scope. Keep network egress controls in place.
