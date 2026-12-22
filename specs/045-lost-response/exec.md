# Execução — Resposta perdida

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/cluster.ps1` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestCluster/LostResponse abortou a conexão depois de registrar o efeito. O processo registrou panic por referência nil e o cliente recebeu EOF. Outra réplica retornou 409 durante o lock. Após a expiração real, o novo POST recebeu 201 e duplicou o efeito. O teste mede chamadas, sem transações financeiras reais.

[Código](../../tests/external/cluster_test.go) · [Reprodução](../../tests/README.md)
