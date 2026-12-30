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
[Choose delivery by order](flow.md) | [decisions.yaml](https://wrenchapps.github.io/GoWrench/examples/decisions.yaml) | `POST /shipping · {"express":true}` | `express`
[Look up price and stock in parallel](flow.md) | [composition.yaml](https://wrenchapps.github.io/GoWrench/examples/composition.yaml) | `GET /offer` | `{"name":"CAFÉ","price":12.5,"units":7}`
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

## Repository root examples

Pick one file at a time. Start by saving `configAppMath.yaml` in your current directory and running this in Bash with Docker. The route forwards the result to a mock in the same container.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PORT=9090 -e PATH_FILE_CONFIG=/math.yaml -v "${PWD}/configAppMath.yaml:/math.yaml:ro" wrenchapps/wrench:latest
```

In another terminal send `4`. The steps add 2, subtract 3, multiply and divide by 3, then reverse the sign.

```bash
curl -i http://localhost:9090/api/math -H 'Content-Type: application/json' -d '{"budget":{"value":4}}'
```

HTTP 200 · `{"budget":{"value":-3}}`

If the mock is unreachable, check that `PORT` is 9090 inside the container. Stop with Ctrl+C. To try a different file, change the name before `:/math.yaml` and set up the resources in the table. Use disposable environments for writes. Automated manifest checks do not verify external connectivity.

Goal | File | Route | Setup
---|---|---|---
Calculate with `budget.value` | [configAppMath.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppMath.yaml) | `POST /api/math` | `PORT=9090`
Convert dates and lists | [configAppContractMaps.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppContractMaps.yaml) | `POST /api/map` | `PORT=9090`
Handle a simulated 400 | [configAppFlowContractMap.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppFlowContractMap.yaml) | `POST /api/test` | `9090`
Transform a payment from a file | [configApp_map_flow.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configApp_map_flow.yaml) | `GET /api/json` | `PORT=9090, test.json`
Combine routes, headers and mocks | [configApp.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configApp.yaml) | `GET /api/customer` | `PORT=9090, SNS_TOPIC_ARN, test.json`
Forward a path ID | [configAppParameterRequest.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppParameterRequest.yaml) | `GET /api/transactions/42` | `UPSTREAM_URL`
Proxy a path prefix | [configAppProxy.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppProxy.yaml) | `/jsons` | `UPSTREAM_URL`
Inspect request tags | [configAppTags.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppTags.yaml) | `POST /api/mock` | `OTLP localhost:4318`
Replay the same request | [configAppIdemp.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppIdemp.yaml) | `POST /api/mock` | `REDIS_CONNECTION`
Use another Redis configuration | [configAppIdemp2.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppIdemp2.yaml) | `POST /api/mock2` | `REDIS_CONNECTION`
Limit per minute | [configAppRateLimit.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppRateLimit.yaml) | `POST /api/mock` | `Redis localhost:6379, partner-key`
Publish by ID | [configAppKafka.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppKafka.yaml) | `POST /api/producer_message` | `Kafka localhost:29092`
Publish to a stream | [configAppNats.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppNats.yaml) | `POST /api/push_message` | `NATS_SERVER_ADDRESS, JetStream`
Write a record | [configAppDynamodb.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppDynamodb.yaml) | `POST /api/person` | `LocalStack :4566, test`
Sign with RSA | [configAppSignature.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppSignature.yaml) | `POST /api/sign_test` | `PRIVATE_KEY_BASE64`
Send a signed message | [configAppHash.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppHash.yaml) | `POST /api/hmac_test` | `HMAC_KEY, API_KEY, CLIENT_REQUEST_ID, CLIENT_CUSTOM_AUTH_*, CONSULT_PREPAYMENT_URL`
Use a client certificate | [configAppTls.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppTls.yaml) | `/antares` | `DEMO_BASE_URL, DEMO_BASIC_AUTH, DEMO_*BASE64*`

For file routes, mount a fictitious `test.json` at `/test.json` in the container. The extra `configApp.yaml` routes `/api/hellos` and `/api/hello/{id}` require a server on port 5250 and `/api/sns` publishes to the configured topic. In `configAppTls.yaml` and `configAppHash.yaml`, supply the environment variables named in braces in your test environment.
