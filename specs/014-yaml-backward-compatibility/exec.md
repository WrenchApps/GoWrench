# Execução — Compatibilidade YAML

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../tests/integration/legacy_test.go)

Base local 6461788, Docker Desktop, Go 1.23.

    go test ./tests/integration -run TestLegacy

**Incompatibilidade confirmada.** O exemplo flow.yaml de 9df8b01 sem status no segundo mock é recusado pela validação. Se for executado diretamente, ocorre panic com código HTTP zero. O modo estrito falhou ao exigir a compatibilidade anterior. O exemplo com referência explícita ao status da action anterior manteve 201, a saudação e o header X-Flow.

O arquivo original está em `tests/integration/testdata/legacy-flow.yaml`. Consulte o [diagnóstico estrito](../../tests/README.md). Não há manifestos de clientes nesta amostra.
