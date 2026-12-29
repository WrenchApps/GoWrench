# Integrações

Os modelos abaixo usam nomes de rede fictícios. Cada bloco é um manifesto independente em `docs/examples`. Ajuste os endereços para a rede do contêiner antes de iniciar.

## HTTP · gateway.yaml

Para expor apenas `GET /catalog`, encaminhe a chamada a um destino fixo. Troque a URL de exemplo por um serviço de teste. O header `X-Request-ID` é calculado para cada chamada.

```yaml
service: {name: gateway, version: "1"}
api:
  endpoints:
    - {route: /catalog, method: get, actionId: fetch}
actions:
  - id: fetch
    type: httpRequest
    http:
      request:
        method: get
        url: https://catalog.example.invalid/items
        headers:
          X-Request-ID: "{{wrenchContext.request.headers.X-Request-ID}}"
```

```bash
curl -i -H 'X-Request-ID: demo' http://127.0.0.1:9090/catalog
```

Para streaming, consulte as incompatibilidades de `isProxy` e `streamResponse` na [referência](reference.md).

## Redis · policies.yaml

Use um Redis descartável na rede local. A cota é por cliente e o recibo dura 60 segundos. Para configurar por minuto, defina explicitamente `requestsPerSecond: -1`. O valor omitido vira zero e a validação rejeita dois períodos não negativos. Em produção, obtenha a identidade de uma fonte confiável.

```yaml
service: {name: checkout, version: "1"}
connections:
  redis:
    - {id: cache, addresses: ["redis:6379"], tls: false}
rateLimits:
  - id: quota
    redisConnectionId: cache
    keys: ["{{wrenchContext.request.headers.X-Client}}"]
    requestsPerSecond: -1
    requestsPerMinute: 30
    burstLimit: 5
idemps:
  - id: receipt
    redisConnectionId: cache
    scope: "{{wrenchContext.request.headers.X-Client}}"
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 60
api:
  endpoints:
    - route: /checkout
      method: post
      rateLimitId: quota
      idempId: receipt
      actionId: accepted
actions:
  - id: accepted
    type: httpRequestMock
    http:
      mock: {statusCode: 202, contentType: text/plain, body: accepted}
```

```bash
curl -i -X POST -H 'X-Client: demo' -H 'X-Order: 42' http://127.0.0.1:9090/checkout
```

Repita a chamada com a mesma chave para recuperar a resposta 202. Sem escopo ou chave, espere 400. O limite pode produzir 429 antes da consulta ao cache.

## Kafka, NATS, SNS · events.yaml

Mantenha só as conexões, rotas e actions dos serviços disponíveis. Para Kafka local, crie o tópico `orders`. Para NATS, assine `orders.created`. Com `isStream: true`, configure um stream JetStream para o subject. Para SNS, substitua o ARN e configure região e credenciais AWS. Um tópico FIFO requer `sns.fifo`.

```yaml
service: {name: events, version: "1"}
connections:
  kafka:
    - {id: bus, connectionType: plaintext, bootstrapServers: "kafka:9092"}
  nats:
    - {id: events, serverAddress: "nats://nats:4222"}
api:
  endpoints:
    - {route: /kafka, method: post, actionId: publish}
    - {route: /nats, method: post, actionId: notify}
    - {route: /sns, method: post, actionId: alert}
actions:
  - id: publish
    type: kafkaProducer
    kafka: {connectionId: bus, topicName: orders, messageKey: "{{bodyContext.id}}"}
  - id: notify
    type: natsPublish
    nats: {connectionId: events, subjectName: orders.created}
  - id: alert
    type: snsPublish
    sns: {topicArn: "arn:aws:sns:us-east-1:000000000000:orders"}
```

```bash
curl -i -H 'Content-Type: application/json' -d '{"id":"A1"}' http://127.0.0.1:9090/kafka
```

Troque o caminho por `/nats` ou `/sns`. Confirme o evento no consumidor. Um retorno de publicação não confirma o processamento pelo consumidor.

## DynamoDB · dynamodb.yaml

Este exemplo usa DynamoDB Local e chaves fictícias. Antes da carga, crie a tabela `orders` com chave de partição `id` do tipo string. O GoWrench consulta a tabela na inicialização.

```yaml
service: {name: orders, version: "1"}
connections:
  dynamodb:
    local: true
    localEndpoint: http://dynamodb:8000
    localAwsAccessKeyId: test
    localAwsSecretAccessKey: test
    localAwsRegion: us-east-1
    tables:
      - {id: orders, name: orders, partitionKeyName: id}
api:
  endpoints:
    - {route: /orders, method: post, actionId: save}
actions:
  - id: save
    type: dynamodb
    dynamodb: {tableId: orders, command: create}
```

```bash
curl -i -H 'Content-Type: application/json' -d '{"id":"doc-order"}' http://127.0.0.1:9090/orders
```

A primeira criação retorna 201. Repetir o mesmo ID retorna 409. Para consultar ou excluir, veja os campos de chave e a paginação na [referência](reference.md).
