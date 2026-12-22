# Execução — Recuperação de serviços

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `./tests/external/recovery.ps1`. Serviços descartáveis em rede interna do Compose.

TestBrokerRecovery usou o mesmo roteador antes e depois da parada dos três serviços. Verificou resposta e entrada Redis, mensagem NATS e registros Kafka nos dois momentos. Não há requisições durante a indisponibilidade. O job Kafka executa o cenário em PRs e na main. Workflow verificado com actionlint 1.7.7.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
