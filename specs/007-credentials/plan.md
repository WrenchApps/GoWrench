# Plano — Credenciais de serviço

Servidor HTTP local e dados sintéticos. Chamar as funções de aquisição sem iniciar o ciclo permanente de renovação.

## Constitution Check

Manter os contratos existentes e trabalhar em testes isolados, com dados fictícios e sem alterações
na aplicação (I–VIII). Conferir evidências antes de mudar expectativas.

## Execução

Implementar em `app/startup/token_credentials/credentials_test.go`. Executar da raiz com `go test -v ./app/startup/token_credentials`.
Registrar resultados e pendências em [exec.md](exec.md).
