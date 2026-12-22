# Execução — Expiração do lock

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/cluster.ps1` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestCluster/LockExpiry manteve a primeira operação em andamento durante os 20 segundos do lock. Após a expiração no Redis, a outra réplica chamou novamente o destino e recebeu o segundo recibo. Quando a primeira terminou, seu recibo substituiu o segundo no cache. Houve dois efeitos no total.

[Código](../../tests/external/cluster_test.go) · [Reprodução](../../tests/README.md)
