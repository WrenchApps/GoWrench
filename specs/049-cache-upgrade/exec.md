# Execução — Cache entre versões

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/cluster.ps1` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestCluster/UpgradeAndRollback compartilhou o mesmo Redis entre 9df8b01a930f86f2bb830a4cc7035eaad9232ec2 e o código atual. Nas duas direções houve uma única chamada por chave com 201, corpo e X-Result preservados. A evidência cobre o manifesto de teste, sem certificar versões instaladas em clientes.

[Código](../../tests/external/cluster_test.go) · [Reprodução](../../tests/README.md)

## Correção no PR 83

O [job core](https://github.com/WrenchApps/GoWrench/actions/runs/51128567786/job/157892892993) parou antes dos cenários de cluster. O Go não conseguiu consultar o Git (128) e o PowerShell não conseguiu apagar o binário criado pelo contêiner.

- Em Docker Linux com Go 1.23, um checkout de teste com proprietário diferente reproduziu o erro com `go build -mod=readonly ./app/cmd`. Com `GOFLAGS=-buildvcs=false` os builds normal e com `-race` passaram. A opção se limita aos contêineres do teste.
- `./tests/external/cluster.ps1` passou nos cinco cenários em 40,88 s de teste. O detector reportou a corrida conhecida da spec 044 em modo de caracterização. Nenhum volume de cluster ficou ativo.
- Uma cópia temporária do script com saída 23 após compilar a primeira revisão preservou a falha de build e removeu o volume. A cópia foi excluída.
