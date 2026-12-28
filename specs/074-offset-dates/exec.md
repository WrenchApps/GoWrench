# Execução 074-offset-dates

Base 662a768. Docker Go 1.23. gofmt nos arquivos tocados e `go test -v ./...` passaram. O pacote histórico app/manifest não executou testes. Antes, offsets assinados retornavam 500. Passou `go test -race -count=2 -run "MappedValues|ContractSequence" ./app/contexts ./app/handlers ./tests/integration`. Regressão conjunta GW-10 a GW-14 aprovada com `go test -race ./app/cmd ./app/auth ./app/contexts ./app/handlers ./app/startup ./app/startup/token_credentials ./tests/integration`, `./tests/external/run.ps1 core` e `./tests/external/cluster.ps1` (8 cenários).
