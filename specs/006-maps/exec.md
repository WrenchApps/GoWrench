# Execução — Mapas avançados

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../tests/integration/math_test.go)

```powershell
go test -v ./tests/integration -run TestMath
```

Passou. Com entrada 10, adicionar 2 antes de multiplicar por 3 retornou 36. Inverter a ordem retornou 32. Subtrair 3 e dividir por 2 retornou 3,5. O campo unit foi conservado e label renomeado para name. Espaços e multiplicador não numérico foram rejeitados na validação.
