# Execução — Encerramento do serviço

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestShutdownInFlight enviou SIGTERM ao processo Linux durante uma chamada bloqueada no destino. O processo terminou pelo sinal e o cliente observou EOF antes da resposta. O caso não simula um orquestrador específico.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
