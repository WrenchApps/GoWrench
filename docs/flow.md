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
- Each `flow` step contains one `actionId`, an `if` with `then` or a `switch` with `cases`. Branches are ordered lists of IDs without nested decisions. All IDs must exist, even in rarely used paths.
- Without `equals`, `if` compares against the text `true`. For another value, put `if: "{{bodyContext.plan}}"` and `equals: "pro"` in the same step. Numbers and booleans compare as text. `switch` looks up an exact key. Quote keys such as `"200"`.
- Missing, null or non-scalar JSON follows `else` or `default`. A missing header is an empty string. Omitting the alternative continues to the next step. Ensure each path produces a response.
- Use a single reference in braces. The body is the current step’s input. You can also read `{{bodyContext.actions.lookup.id}}` from a preserved result, `{{wrenchContext.request.uri}}`, `{{wrenchContext.request.uri.params.id}}`, headers or `{{wrenchContext.response.httpStatusCode}}`. Functions, `??` and `???` are unsupported here.
- Denied access, a cache hit or a prior error skips the decision. For error recovery use a later unconditional action with `runEvenIfFlowHasError: true`. Keep authorization in [access policies](security-gateway.md).
