# Execução — Cobertura de código

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../.github/workflows/regression.yaml)

Base local 6461788, Docker Desktop, Go 1.23.

    go test -coverpkg=./app/... -coverprofile=coverage.out ./app/... ./tests/integration

Cobertura local final de **41,9%** das instruções dos pacotes em app. O cálculo inclui os testes em memória e exclui os grupos externos e a carga. A cobertura não representa um percentual de funcionalidades protegidas.

O comando do plano e `go tool cover` produziram coverage.out, coverage.txt e coverage.html. O workflow Regression passou no actionlint local. A publicação do artefato go-coverage aguarda execução no GitHub.
