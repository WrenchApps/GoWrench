# Execução — Regressão contínua

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../.github/workflows/regression.yaml)

```powershell
git diff --check
```

Verificado localmente. actionlint 1.7.7 aceitou o workflow. Três execuções embaralhadas com -race passaram em contexts, token_credentials e tests/integration. Os quatro grupos externos passaram como caracterização, incluindo a falha conhecida do DynamoDB.

A execução normal de go test -v ./... segue bloqueada pelos diagnósticos em tls_settings.go:36 e api_endpoints_validation.go:24. A execução diagnóstica com -vet=off passou. A CI anterior permanece intacta. A execução hospedada depende de publicação da branch e de um PR ou disparo manual.
