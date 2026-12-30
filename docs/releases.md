# Versions and release notes

**Main documentation · latest** · [Docker images](https://hub.docker.com/r/wrenchapps/wrench/tags) · [Official releases](https://github.com/WrenchApps/GoWrench/releases)

Use **Version** beside the language link at the top of any guide. Only `latest` is available today. The menu lists published documentation only.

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
4. At publication, move notes into history with the date, Git tag, exact image, PRs, breaking changes and migration steps. Link the English and Brazilian Portuguese guides under `docs/` at that tag. The portal follows `main`.

## Release notes

### latest · Unreleased changes

- **Documentation** — [Configure with AI](ai.md) and try Docker without a local build.
- **Acceptance testing** — CI and regression on RC pushes. RC images get separate tags.
- **Migration** — Existing manifests remain compatible. When testing an RC, replace `latest` with the corresponding run tag.

### Official history

No official releases have been recorded here yet.
