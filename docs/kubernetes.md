# GoWrench on Kubernetes with Helm

Deploy an API and test `GET /hello` from your computer. Helm installs GoWrench from a package called a *chart*. The chart includes a sample API so you can start without writing YAML.

Use a Kubernetes 1.23+ test cluster with Linux amd64 nodes, Helm 3.8+ and `kubectl`. Open Bash at the repository root, where `charts/gowrench` lives. Check that `kubectl config current-context` points to your test cluster and reserve the `gw-check` namespace for this example.

## 1. Install GoWrench

```bash
helm upgrade --install gateway ./charts/gowrench --namespace gw-check --create-namespace --wait
```

`gateway` is the name of this installation. The chart creates a service called `gw-gateway`, reachable only inside the cluster by default. The command waits for the application to be ready.

## 2. Test from your computer

Connect port 8080 on your computer to port 80 on the service. Keep this terminal open.

```bash
kubectl -n gw-check port-forward svc/gw-gateway 8080:80
```

In **another terminal**, send a request.

```bash
curl -i http://localhost:8080/hello
```

Expect HTTP 200 and the following body.

```json
{"message":"hello"}
```

If port 8080 is busy, use `8081:80` and change the port in the curl command. If installation stalls, run `kubectl -n gw-check get pods` to check whether the containers started.

## 3. Use your own API manifest

To try your API, stop port forwarding with Ctrl+C. Replace `my-api.yaml` with the path to your complete GoWrench manifest.

```bash
helm upgrade gateway ./charts/gowrench -n gw-check --wait \
  --set-file manifest=my-api.yaml
```

Your file replaces the sample API, including `/hello`. Repeat the port forwarding command from step 2 and call a route from your YAML. If your API uses credentials, keep the values in a Secret in the same namespace and pass its name with `--set existingSecret=my-secret`.

## Finish the test

Stop port forwarding with Ctrl+C. Remove the installation when done. The namespace remains available.

```bash
helm uninstall gateway -n gw-check
```

## Alternative for a published chart

If you have access to the published package, you can replace the command in step 1 with the following. If the command shows `$CHART_VERSION`, set that variable to the exact Helm package version available in the GitHub registry. If no package is available, use the local chart in step 1.

```bash
helm upgrade --install gateway oci://ghcr.io/wrenchapps/charts/gowrench --version "$CHART_VERSION" \
  --namespace gw-check --create-namespace --wait
```

To use your own YAML with this installation, append `--set-file manifest=my-api.yaml` to the command above.

## Optional example · one API for two services

Imagine a store with two internal services. The client calls one address and GoWrench chooses the destination by path.

Client request | What the service receives
---|---
`GET /orders/42?expand=items` | `GET http://orders:8080/42?expand=items`
`POST /payments` | `POST http://payments:8080/` with the original body

Open `docs/examples/kubernetes.yaml`. On the first route, `isProxy: true` removes `/orders` and keeps the remaining path and query. The second accepts POST at the exact path `/payments`. `mapResponseHeaders` forwards the `X-Backend` header when the service sends it.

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

**Already have your own services?** Change both `url` fields to addresses reachable from the cluster and use the file in step 3. You can skip the rest of the demo.

### Simulate both services

![GoWrench routes GET /orders/42 to orders and POST /payments to payments.](assets/helm-services.svg)

Use a fresh namespace, `gw-demo`. This script creates two temporary servers that echo their name, method, path and request body. Only these servers use the public Node image. Keep this unauthenticated demo private.

```bash
kubectl create namespace gw-demo
for app in orders payments; do
  kubectl -n gw-demo run "$app" --image=node:22-alpine --env="APP=$app" --port=8080 --command -- node -e '
    require("http").createServer((req, res) => {
      let body = "";
      req.on("data", chunk => body += chunk);
      req.on("end", () => {
        res.setHeader("X-Backend", process.env.APP);
        res.end(JSON.stringify([process.env.APP, req.method, req.url, body]));
      });
    }).listen(8080)'
  kubectl -n gw-demo expose pod "$app" --port=8080
done
kubectl -n gw-demo wait --for=condition=Ready pod/orders pod/payments --timeout=120s
```

### Connect GoWrench to the services

Stop any previous port forwarding on port 8080. Install a separate instance with the store manifest in the same namespace as the servers.

```bash
helm upgrade --install demo ./charts/gowrench -n gw-demo --wait \
  --set-file manifest=docs/examples/kubernetes.yaml
kubectl -n gw-demo port-forward svc/gw-demo 8080:80
```

### Check which service answered

Send both requests from another terminal.

```bash
curl -i 'http://localhost:8080/orders/42?expand=items'
curl -i -H 'Content-Type: application/json' -d '{"id":42}' http://localhost:8080/payments
```

Expect HTTP 200 for both. Look for `X-Backend: orders` and `/42?expand=items` in the first response. In the second, look for `X-Backend: payments` and the request body shown as a string inside the JSON array.

Stop port forwarding with Ctrl+C. Remove only the resources created for this simulation.

```bash
helm uninstall demo -n gw-demo
kubectl -n gw-demo delete service,pod orders payments
```
