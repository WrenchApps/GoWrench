# Execução — Rotação de JWKS

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestJWKSRotation consultou o emissor uma vez. Logo após a troca, o novo token recebeu 401 e o anterior continuou recebendo 200. O processo isolado não mede atualização tardia.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
