# Execução 071-client-cancellation

Base f9362bd. Docker Go 1.23. gofmt nos arquivos tocados e `go test -v ./...` passaram. O pacote histórico app/manifest não executou testes. Antes, o destino continuava ativo por 1 s. `go test -race -count=2 -run 'ClientCancellation|Resilience|Propagation' -v ./tests/integration` passou em proxy e action direta, incluindo erros e recuperação.
