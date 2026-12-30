# Flows and decisions

Start with the image from [Your first API](quick-start.md). Stop the previous container. The new manifest replaces `actionId` with an ordered list called `flowActionId`.

## docs/examples/flow.yaml

```yaml
service:
  name: hello
  version: "1.0.0"

api:
  endpoints:
    - route: /hello
      method: get
      # Run left to right. / A segunda action recebe a resposta da primeira.
      flowActionId: [greeting, mark_response]

actions:
  - id: greeting
    type: httpRequestMock
    http:
      mock:
        statusCode: 200
        contentType: application/json
        body: '{"message":"Hello, GoWrench!"}'
  - id: mark_response
    type: httpRequestMock
    http:
      mock:
        statusCode: 200
        mirrorBody: true
        contentType: application/json
        headers:
          X-Flow: "complete"
```

The first mock sets the current body to the greeting. The second keeps it with `mirrorBody: true` and sets the response headers. Only one HTTP response reaches the caller.

## Verify both steps

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/flow.yaml -v "${PWD}/docs/examples/flow.yaml:/flow.yaml:ro" wrenchapps/wrench:latest
```

In another terminal, run `curl -i http://127.0.0.1:9090/hello`. Look for both `X-Flow: complete` and the original JSON greeting.

Try reversing the IDs and restarting. The greeting still appears, but the header disappears because each mock replaces the headers map. The list controls execution order regardless of where the actions are declared.

[YAML reference](reference.md)

## Choose the next action from the request

Imagine a store offering express or standard delivery. The first route reads the customer’s JSON. The second offers pickup based on the channel. Try both without a database or external service.

Save the file below as [decisions.yaml](https://wrenchapps.github.io/GoWrench/examples/decisions.yaml).

```yaml
service: {name: delivery, version: "1"}
api:
  endpoints:
    - route: /shipping
      method: post
      flow:
        # Read the JSON flag. / Leia o indicador no JSON.
        - if: "{{bodyContext.express}}"
          then: [priority]
          else: [standard]
        # Both paths finish here. / Os dois caminhos terminam aqui.
        - actionId: finish
    - route: /channel
      method: get
      flow:
        - switch: "{{wrenchContext.request.headers.X-Channel}}"
          cases:
            app: [priority]
            store: [pickup]
          default: [standard]
actions:
  - id: priority
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: "express"}
  - id: standard
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: "standard"}
  - id: pickup
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: "pickup"}
  - id: finish
    type: httpRequestMock
    http:
      mock:
        statusCode: 200
        mirrorBody: true
        contentType: text/plain
        headers: {X-Flow: complete}
```

Run this in Bash with Docker from the file directory. Stop the previous example with Ctrl+C. During 1.2 testing, use an RC image that includes `flow`.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/decisions.yaml -v "${PWD}/decisions.yaml:/decisions.yaml:ro" wrenchapps/wrench:latest
```

### Try both paths

In a second terminal, send two orders. Check the body and the header added by the final action.

```bash
curl -i http://localhost:9090/shipping -H 'Content-Type: application/json' -d '{"express":true}'
curl -i http://localhost:9090/shipping -H 'Content-Type: application/json' -d '{"express":false}'
```

Both return HTTP 200 and `X-Flow: complete`. The first returns `express`, the second `standard`. The `if` selects one list of actions, then the flow continues at `finish`.

Now try `switch` with different headers.

```bash
curl -i -H 'X-Channel: store' http://localhost:9090/channel
curl -i -H 'X-Channel: app' http://localhost:9090/channel
curl -i http://localhost:9090/channel
```

Expect HTTP 200 with `pickup`, `express` and `standard`, respectively. If you expected `pickup` and got `standard`, check the spelling of `store`. Comparisons are case-sensitive. Stop the container with Ctrl+C.

### Adapt it to your API

- Choose `actionId` for one action, `flowActionId` for a fixed list or `flow` for runtime decisions. Do not combine `flow` with `isProxy: true`, `streamResponse: true` or the other two fields on one route.
- Each `flow` step contains one `actionId`, a `parallel` group, an `if` with `then` or a `switch` with `cases`. Branches are ordered lists of IDs without nested decisions. All IDs must exist, even in rarely used paths.
- Without `equals`, `if` compares against the text `true`. For another value, put `if: "{{bodyContext.plan}}"` and `equals: "pro"` in the same step. Numbers and booleans compare as text. `switch` looks up an exact key. Quote keys such as `"200"`.
- Missing, null or non-scalar JSON follows `else` or `default`. A missing header is an empty string. Omitting the alternative continues to the next step. Ensure each path produces a response.
- Use a single reference in braces. The body is the current step’s input. You can also read `{{bodyContext.actions.lookup.id}}` from a preserved result, `{{wrenchContext.request.uri}}`, `{{wrenchContext.request.uri.params.id}}`, headers or `{{wrenchContext.response.httpStatusCode}}`. Use `| trim | lowercase` to normalize text. `??` and `???` are unsupported here.
- Denied access, a cache hit or a prior error skips the decision. For error recovery use a later unconditional action with `runEvenIfFlowHasError: true`. Keep authorization in [access policies](security-gateway.md).

## Look up price and stock at the same time

With `GET /offer`, customers see the name, price and stock without supplier details. Two actions simulate the lookups. A third action (`assemble`) starts with an empty object. The [map](maps.md) combines the results and the [schema](security-schemas.md) controls which fields customers see.

[Download composition.yaml](https://wrenchapps.github.io/GoWrench/examples/composition.yaml) or save the following file under that name.

```yaml
service: {name: catalog, version: "1"}
api:
  endpoints:
    - route: /offer
      method: get
      flow:
        # Independent lookups. / As consultas são independentes.
        - parallel: [product, stock]
        - actionId: assemble
      responseSchemaId: offer
      projectResponse: true
actions:
  - id: product
    type: httpRequestMock
    http:
      mock: {statusCode: 200, body: '{"name":"  Café  ","price":12.5,"supplier":"demo"}'}
  - id: stock
    type: httpRequestMock
    http:
      mock: {statusCode: 200, body: '{"units":"7"}'}
  - id: assemble
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: application/json, body: '{}'}
    trigger:
      after: {contractMapId: combine}
contract:
  maps:
    - id: combine
      operations:
        - {op: new, field: supplier, value: "{{bodyContext.actions.product.supplier}}"}
        - {op: new, field: name, value: "{{bodyContext.actions.product.name | trim | uppercase}}"}
        - {op: new, field: price, value: "{{bodyContext.actions.product.price}}"}
        - {op: new, field: units, value: "{{bodyContext.actions.stock.units | integer}}"}
schemas:
  # Only these fields leave the API. / Só estes campos saem da API.
  - id: offer
    type: object
    additionalProperties: false
    required: [name, price, units]
    properties:
      name: {type: string, minLength: 1}
      price: {type: number, minimum: 0}
      units: {type: integer, minimum: 0}
```

Stop the previous example with Ctrl+C to free the port. Use Bash and Docker in the file’s directory. During testing, replace `latest` with the 1.2 build tag containing this feature.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/composition.yaml -v "${PWD}/composition.yaml:/composition.yaml:ro" wrenchapps/wrench:latest
```

In another terminal, run `curl -i http://127.0.0.1:9090/offer`. Check for status 200 and the body `{"name":"CAFÉ","price":12.5,"units":7}`.

To trigger an error, change `"7"` to `"many"`, restart with Ctrl+C and the same command and repeat the request. Conversion fails and the schema requires an integer, so you get 502. Restore the value and stop with Ctrl+C.

Use `parallel` with 2–8 distinct IDs. Each action gets the same input and can use `body.use` for earlier results. The flow waits for all actions and retains the input body, status and headers. Read each result by ID, e.g. `{{bodyContext.actions.stock.units}}`. A failure returns 502 without partial results. External writes already made remain in effect.
