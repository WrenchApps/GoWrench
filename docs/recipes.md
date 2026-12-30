# Runnable recipes

Use the image from [Your first API](quick-start.md) and run from the repository root. Each Docker command starts one API. Run curl in another terminal. Stop with Ctrl+C between examples. In Windows PowerShell use `curl.exe`.

## 1 · Drop an internal field

The [order map](maps.md) renames `code`, duplicates the ID and removes `internal` before echoing the body.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/transform.yaml -v "${PWD}/docs/examples/transform.yaml:/transform.yaml:ro" wrenchapps/wrench:latest
```

```bash
curl -i -H 'Content-Type: application/json' -d '{"code":"A1","internal":true}' http://127.0.0.1:9090/orders
```

**200** · `{"id":"A1","reference":"A1"}`

## 2 · Reuse a preserved result

```yaml
service: {name: encoder, version: "1"}
api:
  endpoints:
    - {route: /encode, method: post, flowActionId: [label, encode, respond]}
actions:
  - id: label
    type: funcStringConcatenate
    body: {preserveCurrentBody: true}
    func:
      concatenate: ["id-", "{{bodyContext.currentBody}}"]
  - id: encode
    type: funcGeneral
    # Encode the saved label. / Codifica o resultado salvo, por exemplo id-42.
    body: {use: "{{bodyContext.actions.label}}"}
    func: {command: "{{func.base64(encode)}}"}
  - id: respond
    type: httpRequestMock
    http:
      mock: {mirrorBody: true, contentType: text/plain}
```

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/encode.yaml -v "${PWD}/docs/examples/encode.yaml:/encode.yaml:ro" wrenchapps/wrench:latest
```

```bash
curl -i --data-binary '42' http://127.0.0.1:9090/encode
```

**200** · `aWQtNDI=`

`label` saves `id-42` while keeping the body. `encode` reads that result and `respond` returns the encoded text. A trailing newline changes the encoding.

## 3 · Limit body size

```yaml
service:
  name: http-example
  version: "1"
  http:
    readHeaderTimeout: 5s
    readTimeout: 30s
    writeTimeout: 30s
    idleTimeout: 60s
    requestTimeout: 15s
    maxRequestBodySize: 10MB
    maxResponseBodySize: 20MB
api:
  endpoints:
    - route: /echo
      method: post
      http:
        # Route limit overrides 10MB. / Esta rota usa 1MiB em vez do limite geral.
        maxRequestBodySize: 1MiB
      actionId: echo
actions:
  - id: echo
    type: httpRequestMock
    http:
      mock:
        mirrorBody: true
        contentType: text/plain
```

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/limits.yaml -v "${PWD}/docs/examples/http-limits.yaml:/limits.yaml:ro" wrenchapps/wrench:latest
```

```bash
curl -i --data-binary 'ping' http://127.0.0.1:9090/echo
```

**200** · `ping`. The route overrides the global limit. Expect 413 above 1 MiB.

[Connect external services](connections.md)
