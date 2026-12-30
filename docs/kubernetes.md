# Kubernetes · Helm

## Install from GHCR

Use Helm 3.8+ with OCI support. For RC and unversioned guides, set CHART_VERSION to the exact version from a successful chart job summary. Only official guides pin it. Use a new namespace for this standalone test.

```bash
helm upgrade --install gateway oci://ghcr.io/wrenchapps/charts/gowrench --version "$CHART_VERSION" \
  --namespace gw-check --create-namespace --wait
kubectl -n gw-check port-forward svc/gw-gateway 8080:80
```

From another terminal run `curl http://localhost:8080/hello` (200, `{"message":"hello"}`). Remove with `helm uninstall gateway -n gw-check`. For your own API add `--set-file manifest=path/to/config.yaml`.

Docker builds do not publish charts. After the workflow reaches main, use Actions → Publish RC Helm chart → Run workflow and select rc/X.Y. Wait for the Docker build at that commit to succeed first. The manual job pairs image X.Y-rc.N with chart X.Y.0-rc.N. Until then, use the PR archive. Only the approved release workflow publishes X.Y.0 with image X.Y. The zero satisfies Helm SemVer. PRs only upload a review archive to Actions. Download and unzip gowrench-chart-review and use the .tgz path instead of the OCI reference and version.

Publishing uses GITHUB_TOKEN with packages: write. For a 403, check organization package creation settings and grant the repository write access in Manage Actions access for existing packages. Package visibility is separate from the public repository. Public packages allow anonymous pulls. For private pulls use helm registry login ghcr.io with a classic token with read:packages via stdin.

## Local test with two private Services

Run from the repository root with Helm 3, kubectl, a disposable Kubernetes 1.23+ Linux amd64 cluster and cluster DNS. The chart targets RC 1.2. The demo has no authentication. Keep it private.

Save the following as `docs/examples/kubernetes.yaml`. The orders proxy removes its prefix and preserves the suffix and query. An explicit POST handles the exact path without a trailing slash.

```yaml
service:
  name: gateway
  version: 1.0.0
api:
  endpoints:
    - {route: /orders, isProxy: true, actionId: orders}
    - {route: /payments, method: post, actionId: payments}
actions:
  - id: orders
    type: httpRequest
    http:
      request:
        url: http://orders:8080
      response:
        mapResponseHeaders: ["X-Backend:X-Backend"]
  - id: payments
    type: httpRequest
    http:
      request:
        method: post
        url: http://payments:8080/
      response:
        mapResponseHeaders: ["X-Backend:X-Backend"]
```

Use Bash in a fresh namespace. The demo Pods echo requests using the public Node image.

```bash
kubectl create namespace gw-demo
for app in orders payments; do
  kubectl -n gw-demo run "$app" --image=node:22-alpine --env="APP=$app" --port=8080 --command -- node -e '
require("http").createServer((req,res)=>{
  let body="";
  req.on("data",chunk=>body+=chunk);
  req.on("end",()=>setTimeout(()=>{
    res.setHeader("X-Backend",process.env.APP);
    res.end(JSON.stringify([process.env.APP,req.method,req.url,body]));
  },req.url.includes("slow")?5000:0));
}).listen(8080)'
  kubectl -n gw-demo expose pod "$app" --port=8080
done
kubectl -n gw-demo wait --for=condition=Ready pod/orders pod/payments --timeout=120s
helm upgrade --install demo charts/gowrench -n gw-demo --wait \
  --set-file manifest=docs/examples/kubernetes.yaml
kubectl -n gw-demo port-forward svc/gw-demo 8080:80
```

In another terminal, expect HTTP 200 and X-Backend equal to orders then payments. Check /42?expand=items and the original JSON body in the respective responses.

```bash
curl -i 'http://localhost:8080/orders/42?expand=items'
curl -i -H 'Content-Type: application/json' -d '{"id":42}' http://localhost:8080/payments
```

## Configuration and exposure

See charts/gowrench/values.yaml. Defaults include two replicas, GET /hello (200), ClusterIP port 80 targeting 9090, image wrenchapps/wrench:1.2-rc.124 (image.tag falls back to appVersion), CPU and memory requests 100m/64Mi and limits 500m/256Mi. Override resources for your workload.

- With a load balancer provider, append `--set service.type=LoadBalancer` to the Helm command. Set service.annotations for the provider. Read the address with `kubectl -n gw-demo get svc gw-demo`. Repeat both requests against that address. Without a provider the address can remain pending.
- Alternatively keep ClusterIP and configure an Ingress controller with `--set ingress.enabled=true,ingress.host=api.example.com,ingress.className=nginx,ingress.tlsSecret=gateway-tls`. Host is required. TLS terminates at the controller with an existing certificate Secret. The Service speaks HTTP. Restrict / and /hc at the edge, authenticate clients and strip untrusted forwarding headers. Only trust client IPs from controlled proxies.
- Set existingSecret to import environment variables from a dedicated Secret in the same namespace. Use placeholders such as {{API_TOKEN}} in the manifest. Never put secrets in values or ConfigMaps. Restart pods after Secret rotation.
- Ingress and autoscaling are off by default. autoscaling.enabled requires CPU requests and the metrics API. The HPA replaces replicaCount (2–6 pods, 75% CPU). Configure the same Redis and keys across replicas for rate limiting and idempotency. Memory caches are per process. The chart provisions no shared storage.

## Upgrade and cleanup

Edit service.version and repeat the Helm command. The manifest checksum triggers a rolling update with one extra Pod and zero unavailable. /hc checks configuration for readiness, TCP checks liveness. Allow 45 seconds for termination including a 5-second preStop delay for routing updates and 30 seconds for shutdown (custom images need /bin/sleep). During rollout, send repeated GETs and a slow /orders/slow request through the load balancer. Check for missing responses and non-200 codes. Port forwarding attaches to one Pod and can disconnect.

```bash
kubectl -n gw-demo rollout status deployment/gw-demo
helm uninstall demo -n gw-demo
kubectl -n gw-demo delete service,pod orders payments
```
