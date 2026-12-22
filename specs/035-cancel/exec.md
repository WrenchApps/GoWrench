# Execução — Cancelamento HTTP

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestClientCancellation confirmou context.Canceled no cliente. Durante o segundo seguinte o destino não observou cancelamento. A janela é limitada e o teste não afirma quanto tempo a operação continuaria.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
