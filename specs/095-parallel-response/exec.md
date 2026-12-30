# Verificação na rc/1.2

- Spec Kit, setup-plan, setup-tasks e check-prerequisites. Base 6db5d34.
- Docker golang:1.26, gofmt nos arquivos Go alterados, GW_UPDATE_FIELDS=1 com TestDocsFields nos dois idiomas.
- `go test -count=1 -v ./tests/integration -run '^TestDocs'` passou incluindo TestDocsAIIndex e TestDocsComposition.
- `go test -v ./...` passou com 147 testes de nível superior aprovados. TestStorage e TestStorageS3Example pulados. Sem validação de armazenamento externo.
- `go test -race -count=2 -shuffle=on ./app/handlers ./app/contexts ./app/manifest/security ./tests/integration -run 'Parallel|Composition|Expression|Schema|Conditional'` passou. Dois servidores HTTP aguardaram as duas chamadas antes de responder.
- `go build -o /tmp/wrench ./app/cmd` e execução em /tmp com PATH_FILE_CONFIG=/src/docs/examples/composition.yaml em contêiner sem rede externa. curl em /offer retornou 200 e `{"name":"CAFÉ","price":12.5,"units":7}`.
- A imagem de homologação depende da integração na RC. O grupo aguarda todas as ações e não desfaz gravações externas.
