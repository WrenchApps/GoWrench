# Execution — #118
Base origin/rc/1.2 f212400, feature/helm-gateway. No Go contract changes.
- Ran resolve-template.ps1 spec-template, setup-plan.ps1, setup-tasks.ps1 and check-prerequisites.ps1 -RequireTasks -IncludeTasks for specs/091-helm-gateway.
- Helm 3.18.6, bash tests/helm/render.sh passed strict lint, defaults, overrides and invalid input. bash -n tests/helm/cluster.sh passed.
- Docker golang:1.26 at repository root, go test -count=1 -v ./tests/integration -run '^TestDocs' passed including TestDocsAIIndex and example validation. TestProxyMethods passed all six cases with -run '^TestProxyMethods'.
- node --test tests/docs/*.test.cjs passed 5/5 on host after Alpine lacked git.
- Docker network with two Node echo containers and wrenchapps/wrench:1.2-rc.124, mounted PATH_FILE_CONFIG. curl verified 200 for /hc, default /hello, GET /orders/42?expand=items and POST /payments. Observed X-Backend, suffix, query, method and JSON body. An initial background curl gave no output. Retested with HttpClient and docker kill --signal TERM during /orders/slow, received complete response. Checked /bin/sleep in image.
- Local kind image download stopped after switching to CI. At 1dd3a1f, bash tests/helm/render.sh and bash tests/helm/cluster.sh passed in GitHub Actions (https://github.com/WrenchApps/GoWrench/actions/runs/52670607196/job/163000726728). Verified default install, two backend routes via ClusterIP, 100 GETs and a slow request during upgrade, rollout and uninstall. CI test and compatibility jobs passed. Provider-backed LoadBalancer, TLS and autoscaling still require separate environment validation.

## GHCR distribution · PR #120
- bash tests/helm/render.sh passed with Helm 3.18.6 for X.Y and X.Y-rc.N, including rejection of latest. Chart source uses a review prerelease distinct from actual RC tags.
- docker run registry:2 bound to loopback only. Ran scripts/release/chart.sh 1.2-rc.42 with temporary local registry address and HTTP flags. Login, push, pull, digest and cmp passed. Removed test registry.
- node --test tests/docs/*.test.cjs passed 5/5, including pinned OCI commands in both languages. go test -count=1 -v ./tests/integration -run '^TestDocs' passed with TestDocsAIIndex.
- Downloaded the review archive from Actions run 52672153642, checked helm show chart and helm template with image 1.2-rc.124. Renamed the source chart version to review.1 to avoid confusion with RC build 1.
- Anonymous GHCR lookup returned 403. No local package writer. The first real upload requires a push to rc/1.2 after review. Check Actions access, package visibility and anonymous pull after creation. No merge, production publication or Git tag.

## Manual RC publication supersedes automatic RC upload
- git diff origin/rc/1.2 --exit-code -- .github/workflows/build-and-deploy.yaml passed. Docker builds no longer publish charts. The first manual dispatch requires helm-rc.yaml on the default branch. Select rc/X.Y after a successful image build for that exact commit.
- node --test tests/docs/*.test.cjs passed 6/6, including wrong ref, missing or mismatched build, RC version selection and stable pinning. Docker golang:1.26 go test -count=1 -v ./tests/integration -run '^TestDocs' passed including TestDocsAIIndex.
- No manual dispatch, GHCR publication or promotion performed. PR archive remains available before promotion.
T009 · Removidos os dois parágrafos em EN e PT-BR. go test -count=1 -v ./tests/integration -run '^TestDocs' em Docker Go 1.26 passou incluindo TestDocsAIIndex. node --test tests/docs/release.test.cjs passou (4/4). Sem alterações operacionais ou testes de cluster.
T010 · AGENTS.md e backlog.md atualizados. Demonstração mantida. go test -count=1 -v ./tests/integration -run '^TestDocs' passou em Docker Go 1.26, incluindo TestDocsAIIndex. Revisão do tutorial e teste em cluster pendentes.
T010 · A orientação final estabelece que o índice técnico deriva dos guias e não orienta a escrita ou a navegação.

T011 · Guias PT-BR e EN revisados no PR 122. Helm 3.18.6 lint --strict charts/gowrench passou. helm template gateway ./charts/gowrench -n gw-check confirmou gw-gateway e /hello. helm template demo ./charts/gowrench -n gw-demo --set-file manifest=docs/examples/kubernetes.yaml confirmou gw-demo e os dois destinos.
Servidores Node extraídos dos dois guias, comparados e exercitados em loopback com portas temporárias. HTTP 200, X-Backend, método, caminho, consulta e corpo conferidos. go test -count=1 -v ./tests/integration -run '^TestDocs' passou em Docker Go 1.26, incluindo TestDocsAIIndex. node --test tests/docs/release.test.cjs passou 4/4. kubectl config get-contexts -o name sem contextos. Sem instalação em cluster ou download OCI.
T012 · SVG lido como XML, viewBox 0 0 800 252. go test -count=1 -v ./tests/integration -run ^TestDocs passou em Docker Go 1.26 incluindo navegação e índice.
