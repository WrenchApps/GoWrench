# Evidências
- Antes das correções, `./tests/external/run.ps1 core` publicou a mensagem cancelada (204) e `./tests/external/run.ps1 dynamodb` gravou o pedido cancelado (201).
- Após gofmt, os dois comandos passaram. CanceledWrite também verificou ausência do item por leitura consistente. CanceledNATS verificou ausência de entrega. CanceledJetStreamAck passou em nova execução core com assinante que retém a confirmação.
- Docker golang:1.26, `go test -v ./...` passou, incluindo TestOutboundContext, TestCircuitCallerCancellationAndTimeout e TestPublishSNSCancellation.
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 "-checks=inherit,SA9003" ./...` passou sem diagnósticos. Removidos os 19 registros e o comparador. Mensagens internas de TLS e obtenção de JWT foram normalizadas. Respostas HTTP de idempotência preservadas.
- NATS comum só permite verificar o contexto antes de enviar. Cancelar a espera de confirmação não reverte entregas.
