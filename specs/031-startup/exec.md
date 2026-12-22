# Execução — Inicialização

Teste em `app/startup/health_test.go`. Formatação com `gofmt -w`.

Em Docker com Go 1.23, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup ./app/startup/token_credentials ./tests/integration` passaram.

Serviço válido retorna 200 e inválido retorna 500. Após remover o erro da dependência, /hc continua em 500 até limpar o cache. O modo estrito falhou conforme [guia](../../tests/README.md). Correção pendente em mudança separada.
