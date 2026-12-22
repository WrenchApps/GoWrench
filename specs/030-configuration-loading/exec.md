# Execução — Carga de configuração

Teste em `tests/integration/configuration_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

Verificados diretórios aninhados, caminhos explícitos, ambiente, conflito e arquivo ausente.
