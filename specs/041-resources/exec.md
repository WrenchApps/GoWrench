# Execução — Recursos HTTP

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestProxyResources mediu 7 goroutines e 1 conexão após 10 chamadas e novamente após mais 150. O heap após GC passou de 1894256 a 2019024 bytes nessa execução. Os limites de crescimento de 10 goroutines, 3 conexões e 16 MiB detectam apenas aumentos grandes nessa janela.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
