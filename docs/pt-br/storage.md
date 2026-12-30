# Armazenamento de objetos

O [exemplo local](../examples/storage.yaml) grava arquivos em um volume privado. Execute na raiz do repositório.

```bash
docker pull wrenchapps/wrench:latest
docker run --rm -p 127.0.0.1:9090:9090 -e STORAGE_ROOT=/home/nonroot/objects -e PATH_FILE_CONFIG=/storage.yaml -v "${PWD}/docs/examples/storage.yaml:/storage.yaml:ro" -v wrench-documents:/home/nonroot wrenchapps/wrench:latest
```

Em outro terminal, execute os comandos abaixo. No Windows PowerShell 5.1 use `curl.exe`. O download retorna `example` e a lista inclui `documents/demo`.

```bash
curl -H "X-File-Id: demo" -H "Content-Type: text/plain" --data-binary "example" http://127.0.0.1:9090/upload
curl -H "X-File-Id: demo" http://127.0.0.1:9090/download
curl http://127.0.0.1:9090/documents
```

Este exemplo é local e sem autenticação. Antes de expor as rotas, autorize cada operação e derive o escopo da chave de uma identidade verificada. Um cabeçalho fornecido pelo cliente não isola empresas. Para conteúdo não confiável, valide o tipo e aplique limites também na entrada HTTP.

## Manifesto local · storage.yaml

```yaml
service:
  name: documents
  version: "1.0.0"
connections:
  storage:
    - id: documents
      provider: local
      local:
        root: "{{STORAGE_ROOT}}"
api:
  endpoints:
    - {route: /upload, method: post, actionId: uploadDocument}
    - {route: /download, method: get, actionId: downloadDocument}
    - {route: /documents, method: get, actionId: listDocuments}
actions:
  - id: uploadDocument
    type: objectStorage
    objectStorage:
      connectionId: documents
      operation: put
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
      maxBytes: 8388608
  - id: downloadDocument
    type: objectStorage
    objectStorage:
      connectionId: documents
      operation: get
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
  - id: listDocuments
    type: objectStorage
    objectStorage:
      connectionId: documents
      operation: list
      prefix: documents/
      after: "{{wrenchContext.request.headers.X-After}}"
      limit: 20
```

## S3 · AWS, MinIO, Cloudflare R2

O exemplo `docs/examples/storage-s3.yaml` usa um MinIO descartável no mesmo ambiente de rede do processo, com bucket `storage-contract` já criado. Em contêineres separados, use o endereço do serviço na rede Docker. Configure as credenciais do SDK no ambiente.

```yaml
service: {name: documents, version: "1"}
connections:
  storage:
    - id: documents
      provider: s3
      s3:
        bucket: storage-contract
        region: us-east-1
        endpoint: http://127.0.0.1:9000
        pathStyle: true
api:
  endpoints:
    - {route: /upload, method: post, actionId: uploadDocumentS3}
    - {route: /download, method: get, actionId: downloadDocumentS3}
actions:
  - id: uploadDocumentS3
    type: objectStorage
    objectStorage:
      connectionId: documents
      provider: s3
      operation: put
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
      maxBytes: 8388608
  - id: downloadDocumentS3
    type: objectStorage
    objectStorage:
      connectionId: documents
      provider: s3
      operation: get
      key: "documents/{{wrenchContext.request.headers.X-File-Id}}"
```

Repita os comandos de upload e download acima. `provider: s3` na action exige correspondência com a conexão. Para trocar o destino sem editar as actions, use o exemplo local sem essa restrição.

## Trocar o destino

Mantenha as actions e substitua apenas `connections`. Defina as variáveis no processo do GoWrench e reinicie. A troca não migra arquivos.

```yaml
connections:
  storage:
    - id: documents
      provider: s3
      s3:
        bucket: "{{STORAGE_BUCKET}}"
        region: "{{STORAGE_REGION}}"
        endpoint: "{{STORAGE_ENDPOINT}}"
        pathStyle: true
    - id: temporary
      provider: memory
```

Crie o bucket antes do uso. Para MinIO informe a URL acessível pelo contêiner e mantenha `pathStyle: true`. Para AWS S3 remova `endpoint` e `pathStyle`. Para R2 informe o endpoint S3 da conta e região `auto`. As credenciais vêm da cadeia padrão do SDK AWS, incluindo identidade de execução ou `AWS_ACCESS_KEY_ID` e `AWS_SECRET_ACCESS_KEY`. Validação local não confirma permissões nem conectividade.

Cada `id` é único. Memory perde os dados ao reiniciar. Local precisa de `local.root`, um diretório privado e exclusivo por instância. Os arquivos internos contêm metadados e usam nomes derivados da chave. A listagem local percorre o diretório.

## Action objectStorage

Use `type: objectStorage`, `objectStorage.connectionId` e `operation`. O ID da action é livre. Para exigir S3, inclua `provider: s3` em `objectStorage`. Apontar para Local falha antes de servir. Omita essa restrição para preservar portabilidade. Blocos de outros providers e opções desconhecidas dentro de `objectStorage` são inválidos.

| Operação | Entrada | Resultado HTTP 200 |
|---|---|---|
| put | key e corpo binário | JSON com key, substitui se existir |
| get | key | Anexo com bytes e Content-Type |
| stat | key | key, size em bytes e contentType |
| exists | key | JSON com exists |
| delete | key | JSON com key, inclusive se ausente |
| list | prefix, after e limit opcionais | keys em ordem e next se houver outra página |

A chave aceita texto literal ou uma expressão no final. Use até 1024 bytes UTF-8, sem caminho absoluto, segmentos vazios, `.`, `..`, barra invertida ou dois-pontos. Para paginar, envie `next` como `after` exclusivo (no exemplo, cabeçalho `X-After`). Limite padrão de 100, máximo de 1000.

`maxBytes` vale para put e get, com padrão de 32 MiB na action. Upload direto com chave literal ou de cabeçalho e sem body, trigger, autorização, limite de taxa ou idempotência usa streaming. Download direto sem transformação posterior, preservação ou idempotência também. Fluxos compostos podem ler o corpo inteiro antes de aplicar o limite. Use `body.preserveCurrentBody` e `body.use` para compor etapas.

Entrada inválida retorna 400, acesso negado 403, objeto ausente 404, tamanho excedido 413, indisponibilidade 503 e cancelamento 504 quando ainda é possível responder.

## Go

Injete `wrench/storage.Storage` no consumidor. Feche o leitor de `Get`. Use `errors.Is` com os erros do pacote. No contrato Go, `MaxBytes: 0` significa sem limite.

```go
func save(ctx context.Context, store storage.Storage, src io.Reader) error {
    return store.Put(ctx, "documents/demo", src, storage.PutOptions{
        ContentType: "text/plain", MaxBytes: 8 << 20,
    })
}
```
