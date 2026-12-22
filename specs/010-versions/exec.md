# Execução — Comparação de versões

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../tests/versions/compare.ps1)

```powershell
./tests/versions/compare.ps1 -Baseline 9df8b01 -Candidate 7972005
./tests/versions/compare.ps1 -Baseline 9df8b01 -Candidate 7972005 -OriginalExamples
```

Comparação local entre 9df8b01 (main antes do merge) e 7972005 (merge da RC). Cada binário foi compilado a partir do Git e executado sem rede externa.

- Exemplos corrigidos no diretório de trabalho — oito de oito respostas iguais em status, Content-Type, X-Flow e corpo.
- Exemplos originais com `-OriginalExamples` — seis de oito iguais. No flow, GET /hello e GET /HELLO passaram de 200 para conexão encerrada sem resposta. A RC registrou `invalid WriteHeader code 0`. O segundo mock usa mirrorBody sem statusCode. O comparador retornou falha como esperado.
- Atribuir statusCode 200 no segundo mock foi suficiente neste exemplo. Para consumidores que precisam herdar outro status, avaliar o contrato de cada fluxo antes de migrar.

As versões implantadas pelas empresas não foram identificadas no repositório. O resultado compara apenas as duas revisões locais.
