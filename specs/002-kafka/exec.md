# Execução — Kafka

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../tests/external/kafka_test.go)

```powershell
./tests/external/run.ps1 kafka
```

Passou. Kafka 3.9.1 recebeu uma mensagem no tópico orders com chave A1, header source igual a fixture e corpo JSON idêntico ao enviado. A action respondeu 200 com corpo vazio.
