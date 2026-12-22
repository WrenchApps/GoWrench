# Execução — Proxy HTTP

Teste em `tests/integration/proxy_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

Cinco métodos exercitados com parâmetros, query e filtragem de cabeçalhos.
