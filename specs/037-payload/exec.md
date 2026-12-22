# Execução — Corpos grandes

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `go test -v ./...`. Também passou `go test -race -shuffle=on -count=3 ./app/cmd ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestLargePayload preservou os 4 MiB binários byte a byte. BenchmarkLargePayload mede a ida e volta completa, incluindo o servidor de teste e a gravação da resposta. Com `go test ./tests/integration -run '^$' -bench '^BenchmarkLargePayload$' -benchmem -benchtime=3x`, observei 46594509 B/op e 495 alocações/op em Docker. Essa amostra não define um limite de desempenho.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
