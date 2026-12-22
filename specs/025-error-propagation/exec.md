# Execução — Propagação de erros

Teste em `tests/integration/propagation_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram. `./tests/external/run.ps1 core` passou em modo padrão.

Após 503, o fluxo padrão pula o destino. Com recuperação, retorna 202. Em Redis, a chave repetida evita nova chamada. Já o limite com recuperação produz 201 e duas chamadas em vez de 429 e uma chamada. O modo estrito falhou conforme [guia](../../tests/README.md). Correção pendente em mudança separada.
