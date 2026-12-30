# Execution — #118
Base origin/rc/1.2 f212400, feature/helm-gateway. No Go contract changes.
- Ran resolve-template.ps1 spec-template, setup-plan.ps1, setup-tasks.ps1 and check-prerequisites.ps1 -RequireTasks -IncludeTasks for specs/091-helm-gateway.
- Helm 3.18.6, bash tests/helm/render.sh passed strict lint, defaults, overrides and invalid input. bash -n tests/helm/cluster.sh passed.
- Docker golang:1.26 at repository root, go test -count=1 -v ./tests/integration -run '^TestDocs' passed including TestDocsAIIndex and example validation. TestProxyMethods passed all six cases with -run '^TestProxyMethods'.
- node --test tests/docs/*.test.cjs passed 5/5 on host after Alpine lacked git.
- Docker network with two Node echo containers and wrenchapps/wrench:1.2-rc.124, mounted PATH_FILE_CONFIG. curl verified 200 for /hc, default /hello, GET /orders/42?expand=items and POST /payments. Observed X-Backend, suffix, query, method and JSON body. An initial background curl gave no output. Retested with HttpClient and docker kill --signal TERM during /orders/slow, received complete response. Checked /bin/sleep in image.
- kind create cluster with kindest/node:v1.33.1 waiting on node image download. T004 pending cluster execution. CI exercises ClusterIP and rolling updates. A provider-backed LoadBalancer, TLS and scaling require separate verification.
