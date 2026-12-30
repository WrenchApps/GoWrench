# YAML examples

Choose by outcome. Open a file for the complete YAML or follow a local example’s goal for instructions.

## Try it in two terminals

With Docker and curl in Bash, save `transform.yaml` from the table below in your current folder. Run one API at a time and stop it with Ctrl+C.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/app.yaml -v "${PWD}/transform.yaml:/app.yaml:ro" wrenchapps/wrench:latest
```

In the second terminal, check that the response omits `internal`.

```bash
curl -i http://127.0.0.1:9090/orders -H 'Content-Type: application/json' -d '{"code":"A1","internal":true}'
```

HTTP 200 · `{"id":"A1","reference":"A1"}`

## Local · no external services

Replace only `transform.yaml` in the Docker command and use the selected route. All return HTTP 200 for the inputs shown.

Goal | File | Route and body | Check
---|---|---|---
[Return JSON](quick-start.md) | [hello.yaml](https://wrenchapps.github.io/GoWrench/examples/hello.yaml) | `GET /hello` | `{"message":"Hello, GoWrench!"}`
[Chain two actions](flow.md) | [flow.yaml](https://wrenchapps.github.io/GoWrench/examples/flow.yaml) | `GET /hello` | `X-Flow: complete`
[Drop an internal field](maps.md) | [transform.yaml](https://wrenchapps.github.io/GoWrench/examples/transform.yaml) | `POST /orders · {"code":"A1","internal":true}` | `{"id":"A1","reference":"A1"}`
[Choose a default name](maps.md) | [expressions.yaml](https://wrenchapps.github.io/GoWrench/examples/expressions.yaml) | `POST /profile · {"user":{}}` | `display = "guest"`
[Sum prices](maps.md) | [operations.yaml](https://wrenchapps.github.io/GoWrench/examples/operations.yaml) | `POST /summary · {"code":"a","items":[]}` | `total = 0`
[Validate orders](security-schemas.md) | [security-schemas.yaml](https://wrenchapps.github.io/GoWrench/examples/security-schemas.yaml) | `POST /orders · {"amount":1,"customer":{"email":"user@example.com"}}` | `{"accepted":true}`
[Require an API key](security-gateway.md) | [security-gateway.yaml](https://wrenchapps.github.io/GoWrench/examples/security-gateway.yaml) | `GET /orders · X-API-Key: local-demo-key` | `ok`
[Restrict destinations](security-outbound.md) | [outbound-security.yaml](https://wrenchapps.github.io/GoWrench/examples/outbound-security.yaml) | `GET /catalog` | `{"items":[]}`
[Encode as Base64](recipes.md) | [encode.yaml](https://wrenchapps.github.io/GoWrench/examples/encode.yaml) | `POST /encode · 42` | `aWQtNDI=`
[Limit body size](recipes.md) | [http-limits.yaml](https://wrenchapps.github.io/GoWrench/examples/http-limits.yaml) | `POST /echo · ping` | `ping`

## Templates requiring setup

Manifest validation does not test connectivity. Set endpoints and variables before startup. Use disposable resources for write tests.

Goal | File | Prepare first
---|---|---
Forward a header | [gateway.yaml](https://wrenchapps.github.io/GoWrench/examples/gateway.yaml) | HTTP API
Get a client token | [outbound.yaml](https://wrenchapps.github.io/GoWrench/examples/outbound.yaml) | OAuth server and API
Protect routes | [jwt.yaml](https://wrenchapps.github.io/GoWrench/examples/jwt.yaml) | JWKS and JWT
Verify a webhook signature | [hmac.yaml](https://wrenchapps.github.io/GoWrench/examples/hmac.yaml) | Signing key
Rate limiting and idempotency | [policies.yaml](https://wrenchapps.github.io/GoWrench/examples/policies.yaml) | Redis
Publish events | [events.yaml](https://wrenchapps.github.io/GoWrench/examples/events.yaml) | Kafka, NATS, SNS
Create an item conditionally | [dynamodb.yaml](https://wrenchapps.github.io/GoWrench/examples/dynamodb.yaml) | DynamoDB Local and table
Write and list files | [storage.yaml](https://wrenchapps.github.io/GoWrench/examples/storage.yaml) | Writable directory
Use a bucket | [storage-s3.yaml](https://wrenchapps.github.io/GoWrench/examples/storage-s3.yaml) | MinIO and credentials
Hash and sign | [files.yaml](https://wrenchapps.github.io/GoWrench/examples/files.yaml) | Files and keys
Configure TLS and telemetry | [production.yaml](https://wrenchapps.github.io/GoWrench/examples/production.yaml) | Certificates and upstream services
Route to two services | [kubernetes.yaml](https://wrenchapps.github.io/GoWrench/examples/kubernetes.yaml) | Internal Kubernetes Services
