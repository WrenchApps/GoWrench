# Execução — TLS e assinatura

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../tests/integration/security_test.go)

```powershell
go test -v ./tests/integration -run TestTLS
```

Passou. O servidor local exigiu e verificou o certificado de cliente. A raiz do servidor de teste foi fornecida pelo httptest. O teste de assinatura verificou os bytes retornados pela action com a chave pública efêmera. A validação de tipo PEM/CRT continua com o diagnóstico preexistente do vet. O teste de carga não comprova essa regra de validação.
