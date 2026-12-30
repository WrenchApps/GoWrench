# Build a manifest

Start with the [minimal manifest](quick-start.md). Edit `route` to change the public URL. Keep the route and change its referenced action to change behavior. IDs must match exactly.

## Route settings

Field | Type | Usage and default
---|---|---
`service.name`, `service.version` | string | Identify the service and version. Declare service only once.
`api.endpoints[].route` | string | Supply the path, such as `/orders/{id}`.
`method` | string | Use `get`, `post`, `put`, `patch` or `delete`. Omit this field for `isProxy: true`.
`actionId` | string | One operation. Must exist in `actions[].id`.
`flowActionId` | string[] | Alternative to `actionId`. Ordered list of IDs.
`flow` | list | Ordered steps with decisions and parallel groups. See [flows and decisions](flow.md). Use instead of `actionId` or `flowActionId`.
| `responseSchemaId` | Optional [response schema](security-schemas.md) ID. |
| `projectResponse` | Drop extra fields before validation. Requires `responseSchemaId`. Default `false`. |
`enableAnonymous` | bool | Defaults to false. True bypasses API authorization on this route.
`idempId`, `rateLimitId` | string | Optional. Reference `idemps` and `rateLimits`.
`isProxy`, `streamResponse` | bool | Both default to false. See the streaming restrictions in the reference.

## How sections connect

Section | Relationship
---|---
`actions` | Each `id` names a `type` and its settings. See the [catalog](actions.md).
`contract.maps` | `trigger.before.contractMapId` / `trigger.after.contractMapId` → `contract.maps[].id`
`connections.storage[]` | `objectStorage.connectionId` → [Local, S3, Memory](storage.md)
`connections` | `redisConnectionId` → Redis, `connectionId` → Kafka/NATS, `tableId` → DynamoDB table.
`tokenCredentials` | `http.request.tokenCredentialId` → `tokenCredentials[].id`
`keys` | `func.sign.keyId` → `keys[].id`
`tls` | `http.request.tlsId` / `tokenCredentials[].tlsId` → `tls[].id`

## Files and environment

**Running the binary directly?** Startup reads `.ENV` and then `.ENV.<APP_ENV>` from the working directory. Values in these files can overwrite process variables, including `PATH_FILE_CONFIG`. To isolate a run, point `PATH_FOLDER_ENV_FILES` at an empty directory with a trailing slash or use the [Docker quick start](quick-start.md). The final image does not include the repository's environment files.

To split a project, move `actions` to `actions.yaml` and keep `service` and `api` in `api.yaml`. Mount both files and use `PATH_FILE_CONFIG=/config/api.yaml,/config/actions.yaml`. Alternatively set `PATH_FOLDER_CONFIG=/config`. Choose one source and avoid relying on file order to override IDs.

Use `name: "{{SERVICE_NAME}}"` with `SERVICE_NAME=orders` in the process environment. Interpolation precedes YAML parsing. In contrast, `{{bodyContext.id}}` is evaluated during a request.

[All fields](fields.md) · [Limits, defaults and validations](reference.md)
