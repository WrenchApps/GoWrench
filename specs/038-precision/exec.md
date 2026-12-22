# Execução — Precisão numérica

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestMappedValues registrou 0.30000000000000004 para 0.1 × 3 e 9007199254740992 para 9007199254740993 × 1. O teste usa json.Number para evitar que a comparação mascare a diferença.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
