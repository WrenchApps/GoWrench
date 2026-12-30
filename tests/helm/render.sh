#!/usr/bin/env bash
set -euo pipefail
chart=charts/gowrench
helm lint --strict "$chart"
defaults=$(helm template demo "$chart")
grep -q 'type: ClusterIP' <<< "$defaults"
grep -q 'replicas: 2' <<< "$defaults"
custom=$(helm template demo "$chart" --set-file manifest=docs/examples/kubernetes.yaml \
  --set service.type=LoadBalancer,autoscaling.enabled=true,existingSecret=demo \
  --set ingress.enabled=true,ingress.host=api.example.com,ingress.tlsSecret=demo-tls)
for expected in 'type: LoadBalancer' 'kind: HorizontalPodAutoscaler' 'kind: Ingress' \
  'secretRef:' 'secretName: "demo-tls"' 'http://orders:8080'; do
  grep -Fq "$expected" <<< "$custom"
done
if grep -q ' replicas:' <<< "$custom"; then exit 1; fi
out=$(mktemp -d)
trap 'rm -f "$out/gowrench-1.2.0-rc.42.tgz" "$out/gowrench-1.2.0.tgz"; rmdir "$out"' EXIT
bash scripts/release/chart.sh 1.2-rc.42 "$out"
bash scripts/release/chart.sh 1.2 "$out"
test -s "$out/gowrench-1.2.0-rc.42.tgz"
test -s "$out/gowrench-1.2.0.tgz"
if bash scripts/release/chart.sh latest "$out"; then exit 1; fi
for invalid in ingress.enabled=true service.type=Other manifest=; do
  if helm template demo "$chart" --set "$invalid" >/dev/null 2>&1; then
    echo "Unexpected success for $invalid" >&2
    exit 1
  fi
done
