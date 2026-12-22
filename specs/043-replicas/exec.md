# Execução — Idempotência entre réplicas

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/cluster.ps1` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestCluster/Replicas recebeu 201 nas duas réplicas para a mesma chave. Corpo e cabeçalho X-Result coincidiram e houve uma chamada ao destino. O destino aguardou 250 ms para criar sobreposição.

[Código](../../tests/external/cluster_test.go) · [Reprodução](../../tests/README.md)
