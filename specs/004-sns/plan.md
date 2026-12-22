# Plano — SNS

Usar LocalStack em rede interna com credenciais fictícias, tópico temporário e assinante HTTP no contêiner da suíte.

## Constitution Check

Manter os contratos existentes e trabalhar em testes isolados, com dados fictícios e sem alterações
na aplicação (I–VIII). Conferir evidências antes de mudar expectativas.

## Execução

Implementar em `tests/external/sns_test.go`. Executar da raiz com `./tests/external/run.ps1 sns`.
Registrar resultados e pendências em [exec.md](exec.md).
