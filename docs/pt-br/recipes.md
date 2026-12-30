# Receitas executáveis

Use a imagem de [Sua primeira API](quick-start.md) e um terminal na raiz do projeto. Cada comando Docker inicia uma API independente. Execute o curl em outro terminal. Pare com Ctrl+C antes de trocar o arquivo. No Windows PowerShell use `curl.exe`.

## 1 · Remover um campo interno

O [mapa de pedidos](maps.md) renomeia `code`, duplica o ID e remove `internal` antes do eco.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/transform.yaml -v "${PWD}/docs/examples/transform.yaml:/transform.yaml:ro" wrenchapps/wrench:latest
```

```bash
curl -i -H 'Content-Type: application/json' -d '{"code":"A1","internal":true}' http://127.0.0.1:9090/orders
```

**200** · `{"id":"A1","reference":"A1"}`

## 2 · Reutilizar um resultado preservado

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

`label` guarda `id-42` sem substituir o corpo. `encode` lê esse resultado, e `respond` devolve o texto codificado. Uma quebra de linha no corpo altera a codificação.

## 3 · Limitar o tamanho do corpo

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

**200** · `ping`. A rota substitui o limite global. Acima de 1 MiB, espere 413.

[Integrar serviços externos](connections.md)
