# Execução — Ciclo de credenciais

Teste em `app/startup/token_credentials/lifecycle_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

A primeira passagem renovou credenciais próximas do vencimento e vencidas. Válidas e desabilitadas foram ignoradas. O intervalo periódico real não foi exercitado.
