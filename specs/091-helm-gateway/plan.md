# Plan
Target rc/1.2 from f212400. Package charts/gowrench with a literal manifest, checksum rollout, private default Service, HTTP readiness and TCP liveness. Test rendering and two upstreams, then publish docs/kubernetes.md, Portuguese counterpart, sidebars, examples, llms.txt and release notes.

## Constitution Check
I–III reuse isProxy unchanged. IV reject missing manifest and gate readiness on /hc. V–VI no shared state changes or embedded credentials. VII run Helm, integration and docs tests. VIII avoid a controller. Reviewed before and after design, no deviations.

Run tests/helm/render.sh and tests/helm/cluster.sh in .github/workflows/ci.yaml. Use a disposable kind cluster with private DNS, two Node echo Pods and a slow request during upgrade. Verify public LoadBalancer separately with a provider.
