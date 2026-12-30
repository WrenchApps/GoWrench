#!/usr/bin/env bash
# Run from the repository root. Only the newly created kind cluster is used.
set -euo pipefail
tmp=$(mktemp -d)
export KUBECONFIG="$tmp/config"
cluster="gw-test-$$"
kind create cluster --name "$cluster" --wait 120s
trap 'kind delete cluster --name "$cluster"; rm -f "$tmp/config" "$tmp/upgrade.yaml"; rmdir "$tmp"' EXIT

for app in orders payments; do
  kubectl run "$app" --image=node:22-alpine --env="APP=$app" --port=8080 --command -- node -e '
require("http").createServer((req,res)=>{
  let body="";
  req.on("data",chunk=>body+=chunk);
  req.on("end",()=>setTimeout(()=>{
    res.setHeader("X-Backend",process.env.APP);
    res.end(JSON.stringify([process.env.APP,req.method,req.url,body]));
  },req.url.includes("slow")?5000:0));
}).listen(8080)'
  kubectl expose pod "$app" --port=8080
done
kubectl wait --for=condition=Ready pod/orders pod/payments --timeout=180s
manifest=docs/examples/kubernetes.yaml
helm install demo charts/gowrench --wait
kubectl exec orders -- node -e 'fetch("http://gw-demo/hello").then(r=>{if(r.status!==200)process.exit(1)})'
helm upgrade demo charts/gowrench --set-file manifest="$manifest" --wait
kubectl rollout status deployment/gw-demo --timeout=120s
kubectl exec orders -- node -e '
const assert = require("node:assert/strict");
async function check(path, app, suffix, body) {
  const method = body ? "POST" : "GET";
  const r = await fetch("http://gw-demo"+path, {
    method, body, headers: {"Content-Type":"application/json","Connection":"close"},
    signal: AbortSignal.timeout(15000)
  });
  assert.equal(r.status,200);
  assert.equal(r.headers.get("x-backend"),app);
  assert.deepEqual(await r.json(),[app,method,suffix,body || ""]);
}
(async()=>{
  await check("/orders/42?expand=items","orders","/42?expand=items");
  await check("/payments","payments","/",JSON.stringify({id:42}));
  const slow = check("/orders/slow","orders","/slow");
  for(let i=0;i<100;i++) {
    await check("/orders/42","orders","/42");
    await new Promise(resolve=>setTimeout(resolve,200));
  }
  await slow;
})();' &
client=$!
sleep 2
sed 's/version: 1.0.0/version: 1.0.1/' "$manifest" > "$tmp/upgrade.yaml"
helm upgrade demo charts/gowrench --set-file manifest="$tmp/upgrade.yaml" --wait
kubectl rollout status deployment/gw-demo --timeout=120s
wait "$client"
helm uninstall demo
