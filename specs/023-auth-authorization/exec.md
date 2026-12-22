# Execução — Autorização

Teste em `tests/integration/authorization_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

JWT expirado retorna 401. Falta de permissão retorna 403. Apenas o fluxo autorizado chamou o destino protegido.
