# Execução — Primeiras chamadas concorrentes

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/cluster.ps1` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestCluster/ColdStart enviou oito POSTs com IDs distintos após /hc, sem aquecer /orders. O binário com -race registrou concorrência em app/cross_funcs/red_func.go, linhas 15 e 16, em GetRedsyncInstance. A execução final interrompeu o processo filho no primeiro relatório. Sem corrida, são verificados os oito IDs, recibos e efeitos. A corrida depende do escalonamento e requer correção separada.

[Código](../../tests/external/cluster_test.go) · [Reprodução](../../tests/README.md)
Com `GOWRENCH_STRICT_REGRESSION=1`, a execução de `./tests/external/cluster.ps1` falhou em TestCluster/ColdStart com o relatório de corrida esperado.
