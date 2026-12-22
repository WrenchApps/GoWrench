# Plano — Desempenho

Montar o roteador antes da medição. Usar o mesmo ambiente e três amostras por cenário.

## Constitution Check

Manter os contratos existentes e trabalhar em testes isolados, com dados fictícios e sem alterações
na aplicação (I–VIII). Conferir evidências antes de mudar expectativas.

## Execução

Implementar em `tests/integration/benchmark_test.go`. Executar da raiz com `go test ./tests/integration -run ^$ -bench BenchmarkAPI -benchmem -count=3`.
Registrar resultados e pendências em [exec.md](exec.md).
