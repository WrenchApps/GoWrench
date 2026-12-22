# Execução — Operações durante indisponibilidade

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`./tests/external/recovery.ps1` passou em modo de caracterização. Workflow validado com `actionlint regression.yaml` na versão 1.7.7.

TestBrokerRecovery iniciou as requisições com os três contêineres parados. Redis retornou 409. NATS retornou 204 e o contador in_msgs registrou uma entrada após a volta, sem garantia de entrega a um assinante. A chamada Kafka terminou com 200 e o leitor confirmou o conteúdo na sequência antes, durante e depois. A leitura do corpo começou na parada, o envio efetivo ao broker pode ocorrer após o retorno.

[Código](../../tests/external/recovery_test.go) · [Reprodução](../../tests/README.md)
