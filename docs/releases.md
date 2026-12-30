# Versions and release notes

**1.2 configuration guide** · [Try expressions and maps locally](maps.md) with JSON, headers and fallbacks. Browse [YAML examples](examples.md) by goal and prerequisite.

## 1.2 acceptance testing

[Contract maps](maps.md) support optional ordered steps, status conditions, projection, conversions and aggregation. Before upgrading, fix repeated or missing `sequence` entries and missing separators in `parse.whenEquals`. Invalid map bodies and null object entries return 500 without partial output. In `parse.whenEquals`, `"{{bodyContext.status.open:active}}"` now also changes `status` from `open` to `active`. Check previously inactive rules using this prefix.

Review [gateway policies](security-gateway.md), [schemas](security-schemas.md), [outbound HTTP](security-outbound.md) and [identity](security-identity.md). Before upgrading, match the JWT algorithm to the issuer and review whole scopes. Previously accepted mismatched methods or partial scopes will be rejected. Adjust Helm probes including /hc when enabling mTLS. Policies and schemas are optional.

**Main documentation · latest** · [Docker images](https://hub.docker.com/r/wrenchapps/wrench/tags) · [Official releases](https://github.com/WrenchApps/GoWrench/releases)

Use **Version** beside the language link at the top of any guide. The menu lists published documentation only.

## Which version am I running?

For [your first API](quick-start.md), use `docker pull wrenchapps/wrench:latest`. The `latest` tag can change. The YAML field `service.version` identifies your API.

| Reference | Meaning |
| --- | --- |
| `1.2` | Major 1, minor 2. We skip patch releases such as 1.2.1. Fixes ship in the next minor. |
| `rc/1.2` | Acceptance testing branch for 1.2. |
| `v1.2` | Example immutable Git tag for an authorized official release. Publishes `wrenchapps/wrench:1.2`. |

## How releases reach production

1. Branch the RC from `main`, the stable baseline. Target the intended RC with feature and fix PRs. Include tests, guides and release notes in both languages.
2. For acceptance testing, find the successful **Build and Push Docker Image** run for the RC commit. With the updated workflow, use `docker pull wrenchapps/wrench:1.2-rc.123` for run 123. Only `main` updates `latest` and the numeric tag. Older branches may still use the previous workflow.
3. After acceptance, promote the RC in one PR to `main`. Sync later RCs. Official publication requires maintainer approval.
4. The portal combines published versions. Its root follows `main`. Each RC has its own address, for example `/GoWrench/versions/1.2-rc/`, and uses the last successful build. The official version lives at `/GoWrench/versions/1.2/`. Switching versions preserves language and page when available.

## Operating the portal

After promoting the automation to `main` for the first time, set **Settings → Pages → Source → GitHub Actions** and run **Versioned documentation** on `main`. It rebuilds the portal after successful Docker builds and official releases. To remove a retired RC from the menu, rerun after deleting its branch. Official versions stay available.

Each RC build also includes an `rc-docs-N` artifact. Serve the extracted directory over HTTP and open `versions/1.2-rc/` for the 1.2 example. This preview works before the first promotion.

Each RC lists PRs merged into its branch and included in the image commit. Titles keep their original language. Document breaking changes and migration steps in both guides before promotion. The official release saves the list in GitHub Releases.

## Approving an official release

1. Configure required reviewers for the `production` environment and limit it to `main`. Protect `v*` tags from updates and deletion. Configure the Docker Hub secrets used by the build.
2. Promote the RC by PR. Wait for CI, Regression and Docker on `main`. The comparison checks eight HTTP responses using the previous `hello` and `flow` examples. Test your own integrations and manifests separately.
3. In **Actions → Publish approved release → Run workflow**, choose `main` and confirm the `vX.Y` tag, promotion PR number and full `main` SHA. Approve the environment. The workflow reuses that commit's image, publishes `X.Y` and creates the Git tag and GitHub Release. Do not create tags manually.

## Release notes

### latest · Unreleased changes

Helm · [Test /hello and deploy your own API on Kubernetes](kubernetes.md).

RC 1.2 · [Kubernetes Helm chart](kubernetes.md) with two replicas, a private Service by default and optional LoadBalancer, Ingress and HPA. No manifest migration.

- **Documentation** — [Configure with AI](ai.md) and try Docker without a local build.
- **Acceptance testing** — CI and regression on RC pushes. RC images get separate tags.
- **Migration** — Existing manifests remain compatible. When testing an RC, replace `latest` with the corresponding run tag.

### Official history

No official releases have been recorded here yet.
