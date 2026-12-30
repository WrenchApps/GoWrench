# What changed in GoWrench

<!-- version-index -->

Choose your release in the **Version** menu. The `-rc` suffix indicates a test build. Check the Docker image tag of your running application. The `service.version` field identifies your API.

**Main documentation · latest** · [Docker images](https://hub.docker.com/r/wrenchapps/wrench/tags) · [Official releases](https://github.com/WrenchApps/GoWrench/releases)

## 1.2 · New features

- **Conditional flows.** Choose the next action using the body, a header or an earlier result. [Try express shipping and store pickup](flow.md).
- **Response composition.** [Run parallel lookups](flow.md), [chain functions](maps.md) and [validate or filter JSON responses](security-schemas.md). All three features are optional and require no migration.
- **Contract maps.** Transform order items, sum prices and select response fields with [ordered operations](maps.md).
- **Gateway.** Configure [access policies](security-gateway.md), [JSON validation](security-schemas.md), [allowed destinations](security-outbound.md) and [identity](security-identity.md).

### Improvements and examples

- Open **Search** with `/` or from the page header, including on mobile. Jump to examples, fields, maps and actions.
- Find a [YAML example by goal](examples.md). All 17 root `configApp*.yaml` files retain their paths and have automated checks.
- Try [GoWrench on Kubernetes](kubernetes.md) with `/hello` before connecting your own services.

### Fixes

Maps reject repeated or incomplete sequences at startup. Invalid input and null object entries in arrays return HTTP 500 without a partial response. `parse.whenEquals` recognizes the `bodyContext` prefix.

### Before upgrading

1. Keep `actionId` and `flowActionId` on existing routes. When adopting `flow`, replace the previous field on that route.
2. List each operation once in `sequence`. Fix `whenEquals` entries missing `:` and check previously inactive `bodyContext` rules.
3. Check your issuer’s JWT algorithm and full scopes. Mismatched algorithms and partial scopes are rejected. For mTLS, adjust Helm probes including `/hc`.

## Release notes

### latest · Change history

See [GitHub releases](https://github.com/WrenchApps/GoWrench/releases) or select a version at the top of the page.

### Official history

Official versions appear here after publication.
