# Fluxos e decisões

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

## Decida a próxima action com o pedido

Imagine uma loja que oferece entrega expressa ou comum. A primeira rota lê o JSON do cliente. A segunda oferece retirada na loja dependendo do canal. Você pode testar ambas sem banco de dados ou serviço externo.

Salve o arquivo abaixo como [decisions.yaml](https://wrenchapps.github.io/GoWrench/examples/decisions.yaml).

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

Na pasta do arquivo, execute com Docker em Bash. Pare o exemplo anterior com Ctrl+C. Durante a homologação da 1.2, use a imagem da RC que inclui `flow`.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/decisions.yaml -v "${PWD}/decisions.yaml:/decisions.yaml:ro" wrenchapps/wrench:latest
```

### Experimente os dois caminhos

Em outro terminal, envie dois pedidos. Confira o corpo e o header que a última action adiciona.

```bash
curl -i http://localhost:9090/shipping -H 'Content-Type: application/json' -d '{"express":true}'
curl -i http://localhost:9090/shipping -H 'Content-Type: application/json' -d '{"express":false}'
```

Espere HTTP 200 e `X-Flow: complete` nas duas chamadas. A primeira devolve `express`, a segunda `standard`. O `if` escolhe uma lista de actions e depois o fluxo continua em `finish`.

Agora teste `switch` variando o header.

```bash
curl -i -H 'X-Channel: store' http://localhost:9090/channel
curl -i -H 'X-Channel: app' http://localhost:9090/channel
curl -i http://localhost:9090/channel
```

Os três retornam HTTP 200, com `pickup`, `express` e `standard`, nessa ordem. Se esperava `pickup` mas recebeu `standard`, confira a grafia de `store`. A comparação diferencia maiúsculas e minúsculas. Encerre o contêiner com Ctrl+C.

### Adapte à sua API

- Escolha `actionId` para uma action, `flowActionId` para uma sequência fixa ou `flow` para decidir em tempo de execução. `flow` não aceita `isProxy: true`, `streamResponse: true` nem os outros dois campos na mesma rota.
- Em `flow`, cada passo contém um `actionId`, um grupo `parallel`, um `if` com `then` ou um `switch` com `cases`. Os ramos são listas de IDs em ordem, sem decisões aninhadas. Todos os IDs precisam existir, mesmo nos caminhos pouco usados.
- Sem `equals`, `if` compara com o texto `true`. Para comparar outro valor, use `if: "{{bodyContext.plan}}"` e `equals: "pro"` no mesmo passo. Números e booleanos são comparados como texto. `switch` procura uma chave exata. Coloque aspas em chaves como `"200"`.
- JSON ausente, nulo ou não escalar segue `else` ou `default`. Um header ausente vale texto vazio. Se omitir o ramo alternativo, o fluxo segue para o próximo passo. Garanta que algum passo produza a resposta em cada caminho.
- Use uma única referência entre chaves. O corpo é o da etapa atual. Também pode ler `{{bodyContext.actions.lookup.id}}` de uma action preservada, `{{wrenchContext.request.uri}}`, `{{wrenchContext.request.uri.params.id}}`, headers ou `{{wrenchContext.response.httpStatusCode}}`. Use `| trim | lowercase` para normalizar texto. `??` e `???` não são aceitos aqui.
- Acesso negado, cache ou erro anterior pulam a decisão. Para recuperar um erro, use uma action comum posterior com `runEvenIfFlowHasError: true`. Mantenha a autorização nas [políticas de acesso](security-gateway.md).

## Consulte preço e estoque ao mesmo tempo

Em `GET /offer`, o cliente vê nome, preço e estoque. O fornecedor fica de fora. Duas actions simulam as consultas e uma terceira (`assemble`) começa com um objeto vazio. O [mapa](maps.md) junta as respostas e o [schema](security-schemas.md) define quais campos podem sair.

[Baixe composition.yaml](https://wrenchapps.github.io/GoWrench/examples/composition.yaml) ou salve o conteúdo abaixo com esse nome.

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

Pare o exemplo anterior com Ctrl+C para liberar a porta. Na pasta do arquivo, use Bash e Docker. Durante a homologação, troque `latest` pela tag da imagem 1.2 que inclui este recurso.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/composition.yaml -v "${PWD}/composition.yaml:/composition.yaml:ro" wrenchapps/wrench:latest
```

Em outro terminal, execute `curl -i http://127.0.0.1:9090/offer`. Confira o status 200 e o corpo `{"name":"CAFÉ","price":12.5,"units":7}`.

Para provocar um erro, troque `"7"` por `"muitas"`, reinicie com Ctrl+C e o mesmo comando e repita a consulta. A conversão falha e o schema exige um inteiro. Você recebe 502. Restaure o valor e encerre com Ctrl+C.

Use `parallel` com 2 a 8 IDs distintos. Cada action recebe a mesma entrada e pode usar `body.use` para ler resultados anteriores. O fluxo aguarda todas e mantém corpo, status e cabeçalhos da entrada. Leia cada resultado por ID, como `{{bodyContext.actions.stock.units}}`. Se uma falhar, o grupo retorna 502 sem resultados parciais. Escritas externas já feitas continuam valendo.
