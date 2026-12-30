# Encadear duas actions

Use a imagem de [Sua primeira API](quick-start.md). Pare o contêiner anterior. O novo manifesto substitui `actionId` por uma lista ordenada chamada `flowActionId`.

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

O primeiro mock define a saudação como corpo atual. O segundo mantém esse corpo com `mirrorBody: true` e define os cabeçalhos da resposta. O cliente recebe uma única resposta HTTP.

## Verifique as duas etapas

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/flow.yaml -v "${PWD}/docs/examples/flow.yaml:/flow.yaml:ro" wrenchapps/wrench:latest
```

Em outro terminal, execute `curl -i http://127.0.0.1:9090/hello`. Procure o cabeçalho `X-Flow: complete` e a saudação JSON original.

Inverta os IDs e reinicie. A saudação continua aparecendo, mas o cabeçalho desaparece porque cada mock substitui o conjunto de cabeçalhos. A lista controla a ordem de execução independentemente da posição das definições.

[Referência YAML](reference.md)
