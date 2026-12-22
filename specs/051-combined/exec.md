# Execução — Políticas combinadas

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/run.ps1 core` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestCombinedPolicies verificou a sequência 401, 201, 401, 201 e 429. Uma única chamada chegou ao destino. A repetição autenticada usou a resposta pública transformada. A tentativa anônima não recebeu o recibo e o limite incluiu Retry-After. O teste usa outro processo para isolar o cliente Redis global.

[Código](../../tests/external/combined_test.go) · [Reprodução](../../tests/README.md)
