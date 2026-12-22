# Execução — Cache entre versões

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/cluster.ps1` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestCluster/UpgradeAndRollback compartilhou o mesmo Redis entre 9df8b01a930f86f2bb830a4cc7035eaad9232ec2 e o código atual. Nas duas direções houve uma única chamada por chave com 201, corpo e X-Result preservados. A evidência cobre o manifesto de teste, sem certificar versões instaladas em clientes.

[Código](../../tests/external/cluster_test.go) · [Reprodução](../../tests/README.md)
