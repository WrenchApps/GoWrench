# Execução — Mapas de contrato

Teste em `tests/integration/contracts_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

Data inválida retorna 500. Número ausente ou booleano em math seguido de concatenate causa panic ao escrever em mapa nil. O modo estrito falhou conforme [guia](../../tests/README.md). Correção pendente em mudança separada.
