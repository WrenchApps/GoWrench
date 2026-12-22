# Plano — DynamoDB

Criar tabela temporária com chave textual no DynamoDB Local. Executar a sequência pelo roteador e conferir o documento lido.

## Constitution Check

Manter os contratos existentes e trabalhar em testes isolados, com dados fictícios e sem alterações
na aplicação (I–VIII). Conferir evidências antes de mudar expectativas.

## Execução

Implementar em `tests/external/dynamodb_test.go`. Executar da raiz com `./tests/external/run.ps1 dynamodb`.
Registrar resultados e pendências em [exec.md](exec.md).
