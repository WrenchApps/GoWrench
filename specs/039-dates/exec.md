# Execução — Fusos horários

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestMappedValues formatou 29/02/2024 em UTC. Entradas com +02:00 e -03:00 retornaram 500 com a mensagem Failed to format values. Não foi possível avaliar a conversão entre dias nesses casos.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
