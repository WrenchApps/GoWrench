# Execução — Credenciais de serviço

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../app/startup/token_credentials/credentials_test.go)

```powershell
go test -v ./app/startup/token_credentials
```

Passou. Client credentials, Basic e formulário personalizado obtiveram o token sintético e retornaram erro sem token no cenário 401. A resposta aninhada preservou nome de header e recarga de 120 segundos. O ciclo de renovação em segundo plano ficou fora deste teste.
