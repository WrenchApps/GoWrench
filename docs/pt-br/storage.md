# Armazenamento de objetos

O [exemplo local](../examples/storage.yaml) grava arquivos em um volume privado. Execute na raiz do repositório.

```bash
docker build -t gowrench:local .
docker run --rm -p 127.0.0.1:9090:9090 -e STORAGE_ROOT=/data -e PATH_FILE_CONFIG=/storage.yaml -v "${PWD}/docs/examples/storage.yaml:/storage.yaml:ro" -v wrench-documents:/data gowrench:local
```

Em outro terminal, execute os comandos abaixo. No Windows PowerShell 5.1 use `curl.exe`. O download retorna `example` e a lista inclui `documents/demo`.

```bash
curl -H "X-File-Id: demo" -H "Content-Type: text/plain" --data-binary "example" http://127.0.0.1:9090/upload
curl -H "X-File-Id: demo" http://127.0.0.1:9090/download
curl http://127.0.0.1:9090/documents
```

Este exemplo é local e sem autenticação. Antes de expor as rotas, autorize cada operação e derive o escopo da chave de uma identidade verificada. Um cabeçalho fornecido pelo cliente não isola empresas. Para conteúdo não confiável, valide o tipo e aplique limites também na entrada HTTP.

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

`maxBytes` vale para put e get, com padrão de 32 MiB na action. Upload direto com chave literal ou de cabeçalho e sem body, trigger ou idempotência usa streaming. Download direto sem transformação posterior, preservação ou idempotência também. Fluxos compostos podem ler o corpo inteiro antes de aplicar o limite. Use `body.preserveCurrentBody` e `body.use` para compor etapas.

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
