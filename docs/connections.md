# Integrations

The templates use example network names. Each block is a standalone manifest in `docs/examples`. Set addresses reachable from the container before starting.

## HTTP · gateway.yaml

Expose `GET /catalog` by forwarding to a fixed upstream. Replace the sample URL with a test service. The `X-Request-ID` header is evaluated per request.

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

For streaming, review `isProxy` and `streamResponse` constraints in the [reference](reference.md).

## Redis · policies.yaml

Use disposable Redis on a local network. The quota is per client and receipts last 60 seconds. For per-minute limits explicitly set `requestsPerSecond: -1`. Omission yields zero and validation rejects two nonnegative periods. In production derive identity from a trusted source.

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

Repeat with the same key to retrieve the 202 response. Missing scope or key yields 400. The quota can return 429 before cache lookup.

## Kafka, NATS, SNS · events.yaml

Keep only connections, routes and actions for available services. Create the local Kafka topic `orders`. Subscribe to `orders.created` in NATS. With `isStream: true`, configure a JetStream stream for the subject. Replace the SNS ARN and configure AWS region and credentials. FIFO topics require `sns.fifo`.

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

Change the path to `/nats` or `/sns`. Verify the event at the consumer. Publish success does not confirm consumer processing.

## DynamoDB · dynamodb.yaml

This example uses DynamoDB Local and dummy keys. Before startup create the `orders` table with a string partition key named `id`. GoWrench describes the table during startup.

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

The first creation returns 201. Repeating the same ID returns 409. See the [reference](reference.md) for key settings and pagination.
