# Execução — Expressões

Teste em `app/contexts/expressions_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

Verificados cabeçalhos, rota, URI, status, corpo e alternativas com zero e false.
