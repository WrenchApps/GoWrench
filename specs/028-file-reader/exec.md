# Execução — Leitura de arquivos

Teste em `tests/integration/files_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

JSON, texto e binário retornaram 202. Arquivo ausente retornou 500.
