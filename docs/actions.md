# Action catalog

Set `id`, `type` and the corresponding block in `actions[]`. Names are case sensitive. Choose a block below and open the linked working configuration.

Type | Minimum configuration | Normal effect | Example
---|---|---|---
`httpRequestMock` | `http.mock.statusCode` or `mirrorBody: true` | Fixed response or echo | [hello](quick-start.md)
`httpRequest` | `http.request.url`, `method` | Sends HTTP and receives the response | [gateway](connections.md)
`objectStorage` | `objectStorage.connectionId`, `operation` | Upload, download, metadata, existence, deletion and listing | [S3 · MinIO · R2 · Local · Memory](storage.md)
`fileReader` | `file.path` | Reads a local file, 500 on failure | files
`kafkaProducer` | `kafka.connectionId`, `topicName` | Publishes to a topic (200) | [events](connections.md)
`natsPublish` | `nats.connectionId`, `subjectName` | Publishes to a subject (204) | [events](connections.md)
`snsPublish` | `sns.topicArn` | Publish accepted (202) | [events](connections.md)
`dynamodb` | `dynamodb.tableId`, `command` | Create returns 201 or 409 if present | [orders](connections.md)
`funcVarContext` | `func.vars` | Evaluates an expression map | files
`funcStringConcatenate` | `func.concatenate` | Joins values in order | [encode](recipes.md)
`funcGeneral` | `func.command` | Expressions, timestamp or Base64 | [encode](recipes.md)
`funcHash` | `func.hash.alg`, `key` | Computes a body HMAC | files
`funcSignature` | `func.sign.keyId`, `algorithm` | Signs the body with RSA and SHA-256 | files

## Upload to S3

Use `type: objectStorage` with `operation: put`. The ID `uploadDocumentS3` names the action. Setting `objectStorage.provider: s3` prevents a Local or Memory connection. See [the complete manifest and commands](storage.md).

## Shared settings

Field | Type | When omitted
---|---|---
`body.use` | string | Actions that select input use the current body.
`body.preserveCurrentBody` | bool | False. The result normally replaces the current body.
`runEvenIfFlowHasError` | bool | False. Earlier failures skip the operation. True allows recovery while respecting cache hits and access denial.
`trigger.before`, `trigger.after` | object | No transformation. Set `contractMapId` to apply a [map](maps.md).

## Files, variables and signing

Template `files.yaml`. Mount `/data/info.json` read-only. Inject `SIGNING_KEY_DER` and `DIGEST_KEY` before starting. The `/info` endpoint returns the file. POSTs to `/sign` and `/digest` Base64-encode their results. The `metadata` action keeps the original body for `digest`. Restrict access before exposing these routes.

```yaml
service: {name: artifacts, version: "1"}
keys:
  - {id: signer, privateRsaKeyDERBase64: "{{SIGNING_KEY_DER}}"}
api:
  endpoints:
    - {route: /info, method: get, actionId: info}
    - {route: /sign, method: post, flowActionId: [sign, printable]}
    - {route: /digest, method: post, flowActionId: [metadata, digest, printable]}
actions:
  - id: info
    type: fileReader
    file:
      path: /data/info.json
      response: {statusCode: 200, contentType: application/json}
  - id: metadata
    type: funcVarContext
    body: {preserveCurrentBody: true}
    func:
      vars: {received: "{{func.timestamp(milli)}}"}
  - id: digest
    type: funcHash
    func:
      hash: {alg: SHA-256, key: "{{DIGEST_KEY}}"}
  - id: sign
    type: funcSignature
    func:
      sign: {keyId: signer, algorithm: SHA-256}
  - id: printable
    type: funcGeneral
    func: {command: "{{func.base64(encode)}}"}
```

Accepted `funcGeneral` commands — `{{func.timestamp(milli)}}`, `{{func.base64(encode)}}`, `{{func.base64Url(encode)}}`. You can also set `func.command: "{{bodyContext.name | trim | uppercase}}"`. See [chained functions](maps.md). A missing result returns 500.

```bash
curl -i http://127.0.0.1:9090/info
curl -i --data-binary 'order-42' http://127.0.0.1:9090/digest
curl -i --data-binary 'order-42' http://127.0.0.1:9090/sign
```
