# Chain two actions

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
