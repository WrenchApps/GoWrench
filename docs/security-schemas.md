# Validate JSON requests and responses

Use one reusable rule to accept orders with a positive amount of at least 0.01 and a customer email. This demo uses a mock response so you can check the result locally without a database.

## Try two orders

Save this as `security-schemas.yaml`. The endpoint selects `order` by ID. The nested `customer` object uses `contact`, which other routes can also reference. The body limit caps the data buffered for validation.

```yaml
service:
  name: orders
  version: "1"
schemas:
  - id: order
    type: object
    required: [amount, customer]
    additionalProperties: false # Only amount and customer / Apenas amount e customer
    properties:
      amount: {type: number, minimum: 0.01}
      customer: {schemaId: contact}
  - id: contact
    type: object
    required: [email]
    properties:
      email: {type: string, format: email}
api:
  endpoints:
    - route: /orders
      method: post
      schemaId: order
      http: {maxRequestBodySize: 64KiB}
      actionId: accepted
actions:
  - id: accepted
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: application/json, body: '{"accepted":true}'}
```

In Bash, set `IMAGE` to the GoWrench 1.2 candidate image containing this feature. From the same directory start Docker with Linux containers and a free port 9090.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/demo.yaml \
  -v "${PWD}/security-schemas.yaml:/demo.yaml:ro" "${IMAGE:?Set IMAGE first}"
```

In another terminal, compare a valid order with one whose amount is zero.

```bash
curl -i -H 'Content-Type: application/json' http://127.0.0.1:9090/orders \
  -d '{"amount":12,"customer":{"email":"user@example.org"}}'
curl -i -H 'Content-Type: application/json' http://127.0.0.1:9090/orders \
  -d '{"amount":0,"customer":{"email":"user@example.org"}}'
```

The first request returns 200 and `{"accepted":true}`. The second returns 400 with `/amount` in the error list. If both succeed, check the image version and the endpoint's `schemaId`. Stop the container with Ctrl+C.

## Adapt the rules

Without `schemaId`, a route keeps its existing behavior. For validation, give each entry under `schemas` a unique string `id`. Use `schemaId` on an endpoint or inside a schema, for example `items: {schemaId: contact}` for an array of contacts. The gateway resolves references across files at startup and rejects missing IDs, cycles, unsupported keywords and external references.

Rules follow this subset of JSON Schema 2020-12. Use `type` to specify which values are allowed. Properties are optional unless listed under `required`. Extra fields are allowed unless explicitly disabled. Formats are enforced.

- `type` (object, array, string, integer, number, boolean, `"null"`), `title`, `description`, `enum`, `const`
- `properties`, `required`, `additionalProperties`, `minProperties`, `maxProperties`
- `items`, `minItems`, `maxItems`, `uniqueItems`
- `minimum`, `maximum`, `exclusiveMinimum`, `exclusiveMaximum`, `multipleOf`
- `minLength`, `maxLength`, `pattern` (Go), `format` (uuid, email, date, date-time, time, ipv4, ipv6, uri, hostname)
- `allOf`, `anyOf`, `oneOf`, `not`, `schemaId`

After authorization and rate limiting, validation checks the JSON body before idempotency and actions. A 400 response contains up to 32 errors with `field` (a JSON Pointer, empty for the root) and `message`. Use one UTF-8 JSON value with unique object keys. Limits are 128 nested containers, 1024 characters per number and an absolute exponent of 1024. Requests above the configured body limit return 413 before validation.

## Control what reaches the client

In the [offer example](flow.md), remove `projectResponse: true` and keep `responseSchemaId: offer`. The response includes `supplier`, forbidden by `additionalProperties: false`, so the route returns 502. By default, validation preserves valid JSON unchanged. Omit `responseSchemaId` to skip this check.

Enable `projectResponse: true` to drop extra fields before validation. Set explicit types, `properties` for objects and `items` for arrays at every level. You can reuse `schemaId`. Filtering excludes schemas with `anyOf`, `oneOf`, `allOf` or `not`.

Validation requires a complete response and cannot use `streamResponse: true`. It covers 2xx except 204 and 205. Invalid JSON, duplicate keys or a schema mismatch return HTTP 502 with `{"message":"Response validation failed"}`.
