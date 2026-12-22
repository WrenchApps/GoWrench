# Execução — Validação de manifestos

Teste em `tests/integration/validation_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

Verificadas rejeições de YAML inválido, métodos, duplicidades e referências ausentes.
