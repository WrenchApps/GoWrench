# Execução 073-decimal-math

Base f9362bd. Docker Go 1.23. gofmt nos arquivos tocados e `go test -v ./...` passaram. O pacote histórico app/manifest não executou testes. Antes, 0.1 × 3 produzia 0.30000000000000004 e 9007199254740993 perdia uma unidade. Passou `go test -race -count=2 -run "Math|MappedValues|ContractSequence" ./app/contexts ./app/handlers ./tests/integration` incluindo divisão por zero e listas.
