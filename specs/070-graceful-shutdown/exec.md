# Execução 070-graceful-shutdown

Base 662a768. Docker Go 1.23. gofmt nos arquivos tocados e `go test -v ./...` passaram. O pacote histórico app/manifest não executou testes. Antes, TestShutdownInFlight registrou EOF no SIGTERM. `go test -race -count=2 -run Shutdown -v ./app/cmd` confirmou a recusa de novas conexões, 201 na operação ativa, saída normal, validação e fechamento forçado. Testado em Linux.
