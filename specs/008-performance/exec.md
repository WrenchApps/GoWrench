# Execução — Desempenho

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../tests/integration/benchmark_test.go)

```powershell
go test ./tests/integration -run ^$ -bench BenchmarkAPI -benchmem -count=3
```

Passou no Docker Linux amd64, Go 1.23, Ryzen 9 5900X. Três amostras por cenário.

| Cenário | ns/op | B/op | Alocações/op |
| --- | --- | --- | --- |
| hello | 6626, 6595, 6584 | 9213 | 56 |
| flow | 7241, 7270, 7281 | 9583 | 65 |

Inclui construção da requisição e gravação em memória. Exclui rede, carga de YAML e montagem do roteador. O valor em bytes representa alocações por operação, não memória residente. Não há limite de desempenho definido.
