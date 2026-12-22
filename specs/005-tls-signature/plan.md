# Plano — TLS e assinatura

Gerar chaves e certificado efêmeros. Conferir autenticação do cliente em servidor local e verificar a assinatura com a biblioteca padrão.

## Constitution Check

Manter os contratos existentes e trabalhar em testes isolados, com dados fictícios e sem alterações
na aplicação (I–VIII). Conferir evidências antes de mudar expectativas.

## Execução

Implementar em `tests/integration/security_test.go`. Executar da raiz com `go test -v ./tests/integration -run TestTLS`.
Registrar resultados e pendências em [exec.md](exec.md).
