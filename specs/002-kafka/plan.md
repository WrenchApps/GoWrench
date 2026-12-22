# Plano — Kafka

Criar tópico com uma partição no broker isolado. Ler a primeira mensagem com um consumidor independente e prazo limitado.

## Constitution Check

Manter os contratos existentes e trabalhar em testes isolados, com dados fictícios e sem alterações
na aplicação (I–VIII). Conferir evidências antes de mudar expectativas.

## Execução

Implementar em `tests/external/kafka_test.go`. Executar da raiz com `./tests/external/run.ps1 kafka`.
Registrar resultados e pendências em [exec.md](exec.md).
