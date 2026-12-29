# Evidências da GW-45

Base origin/main 2d29e81. Docker golang:1.26 e serviços descartáveis.

- Antes da correção, `./tests/external/run.ps1 core` falhou em ReplacedClients. O cliente NATS antigo continuava aberto e o antigo Redis respondia PING.
- Após gofmt e correção, o mesmo comando passou em FailedReplacement, ReplacedClients, CanceledJetStreamAck e demais testes core.
- `go test -v ./...` passou, incluindo TestLateShutdownResult, TestShutdownWorkers e TestRefreshCancellation.
- `go test -race -shuffle=on -count=3 ./app/cmd ./app/handlers ./app/startup/connections ./app/startup/token_credentials` passou.
- Evidência direta do estado dos clientes e do término do envio tardio em testing/synctest. Não mede todas as goroutines de SDKs. Exportadores que nunca retornam ainda dependem de cancelamento cooperativo.
