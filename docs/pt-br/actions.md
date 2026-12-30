# Catálogo de actions

Em `actions[]`, informe `id`, `type` e o bloco correspondente. Os nomes diferenciam maiúsculas e minúsculas. Escolha o bloco na tabela e abra o exemplo completo indicado.

Tipo | Configuração mínima | Efeito normal | Exemplo
---|---|---|---
`httpRequestMock` | `http.mock.statusCode` ou `mirrorBody: true` | Resposta fixa ou eco | [hello](quick-start.md)
`httpRequest` | `http.request.url`, `method` | Envia HTTP e recebe a resposta | [gateway](connections.md)
`objectStorage` | `objectStorage.connectionId`, `operation` | Upload, download, metadados, existência, exclusão e listagem | [S3 · MinIO · R2 · Local · Memory](storage.md)
`fileReader` | `file.path` | Lê arquivo local, erro 500 se falhar | files
`kafkaProducer` | `kafka.connectionId`, `topicName` | Publica no tópico (200) | [events](connections.md)
`natsPublish` | `nats.connectionId`, `subjectName` | Publica no subject (204) | [events](connections.md)
`snsPublish` | `sns.topicArn` | Publicação aceita (202) | [events](connections.md)
`dynamodb` | `dynamodb.tableId`, `command` | Criação retorna 201 ou 409 se já existe | [orders](connections.md)
`funcVarContext` | `func.vars` | Avalia um mapa de expressões | files
`funcStringConcatenate` | `func.concatenate` | Une valores na ordem declarada | [encode](recipes.md)
`funcGeneral` | `func.command` | Expressões, timestamp ou Base64 | [encode](recipes.md)
`funcHash` | `func.hash.alg`, `key` | Calcula HMAC do corpo | files
`funcSignature` | `func.sign.keyId`, `algorithm` | Assina o corpo com RSA e SHA-256 | files

## Upload para S3

Use `type: objectStorage` com `operation: put`. O ID `uploadDocumentS3` identifica a action. O campo `objectStorage.provider: s3` impede o uso de uma conexão Local ou Memory. Veja [o manifesto completo e os comandos](storage.md).

## Opções compartilhadas

Campo | Tipo | Se omitido
---|---|---
`body.use` | string | Lê o corpo atual nas actions que selecionam entrada.
`body.preserveCurrentBody` | bool | False. O resultado normalmente substitui o corpo atual.
`runEvenIfFlowHasError` | bool | False. Erros anteriores pulam a operação. True permite recuperação, sem ignorar cache ou acesso negado.
`trigger.before`, `trigger.after` | objeto | Sem transformação. Use `contractMapId` para ativar um [mapa](maps.md).

## Arquivos, variáveis e assinatura

Modelo `files.yaml`. Monte `/data/info.json` em modo somente leitura. Injete `SIGNING_KEY_DER` e `DIGEST_KEY` antes de iniciar. O endpoint `/info` devolve o arquivo. Os POSTs `/sign` e `/digest` codificam o resultado em Base64. A action `metadata` preserva o corpo original para `digest`. Restrinja o acesso antes de expor estas rotas.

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

Comandos de `funcGeneral` aceitos — `{{func.timestamp(milli)}}`, `{{func.base64(encode)}}`, `{{func.base64Url(encode)}}`. Também pode usar `func.command: "{{bodyContext.name | trim | uppercase}}"`. Veja [funções encadeadas](maps.md). Se a expressão não produzir valor, a action retorna 500.

```bash
curl -i http://127.0.0.1:9090/info
curl -i --data-binary 'order-42' http://127.0.0.1:9090/digest
curl -i --data-binary 'order-42' http://127.0.0.1:9090/sign
```
