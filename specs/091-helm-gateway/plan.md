# Plan
Target rc/1.2 from f212400. Package charts/gowrench with a literal manifest, checksum rollout, private default Service, HTTP readiness and TCP liveness. Test rendering and two upstreams, then publish docs/kubernetes.md, Portuguese counterpart, sidebars, examples, llms.txt and release notes.

## Constitution Check
I–III reuse isProxy unchanged. IV reject missing manifest and gate readiness on /hc. V–VI no shared state changes or embedded credentials. VII run Helm, integration and docs tests. VIII avoid a controller. Reviewed before and after design, no deviations.

Run tests/helm/render.sh and tests/helm/cluster.sh in .github/workflows/ci.yaml. Use a disposable kind cluster with private DNS, two Node echo Pods and a slow request during upgrade. Verify public LoadBalancer separately with a provider.

## OCI delivery · rc/1.2, PR #120
Reuse the existing image build number and approved release tag in build-and-deploy.yaml and release.yaml. Package from charts/gowrench, set appVersion to the exact Docker tag, add zero only for Helm SemVer. Test both paths and negative inputs in tests/helm, upload a review artifact in ci.yaml. Document installation, permissions and version mapping in both Kubernetes guides, release notes and llms.txt. The gateway manifest stays unchanged.
Constitution review I, II, VI–VIII: no runtime changes, isolated registry credentials via stdin, package round-trip and no independent release counter.

## Simplify distribution · PR #120
Supersedes automatic RC publishing. Restore the Docker workflow, use a manual-only workflow for RC charts, keep approved publishing and PR checks. No new version input. Resolve the selected RC commit to a successful image build. Leave RC chart selection explicit in site.cjs, guides and llms.txt. Update release notes and portal tests. Constitution I, VI–VIII reviewed, no runtime changes.
US4 · RC 1.2, destino rc/1.2 (b16adda). Remover apenas os dois parágrafos em docs/kubernetes.md e docs/pt-br/kubernetes.md. Constitution Check sem alteração de contrato, exemplos, workflows ou comandos. Validar portal e versões.
US5 · Na mesma RC 1.2, registrar orientação editorial em AGENTS.md e tarefa futura no backlog da spec. Mudança interna sem alteração do portal, do contrato ou dos exemplos nesta etapa.
US6 · RC 1.2 PR 122. Reescrever docs/{,pt-br/}kubernetes.md, simplificar llms.txt e atualizar notas. Manter o YAML verificado e a substituição de versão OCI. Validar renderização e portal sem modificar o cluster do usuário.
US7 · PR 122, rc/1.2. Inserir diagrama SVG compartilhado em docs/assets, com texto alternativo localizado em ambos os guias. Sem mudança de uso.
