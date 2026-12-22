# Execução — SNS

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../tests/external/sns_test.go)

```powershell
./tests/external/run.ps1 sns
```

Passou. LocalStack 4.4.0 confirmou a assinatura HTTP. O assinante recebeu a notificação com o ARN e a mensagem esperados. A resposta atual é 202 com `{ 'success': 'true' }`, texto com aspas simples que não é JSON válido. Não houve chamada à AWS.
