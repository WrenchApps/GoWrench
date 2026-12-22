# Execução — Texto Unicode

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestMappedValues preservou acentuação, caractere decomposto, ideogramas e emoji após concatenação. O teste não cobre sequências UTF-8 inválidas.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
