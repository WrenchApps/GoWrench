# Execução — Corpos grandes em paralelo

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`go test -v ./...` passou em modo de caracterização. Também passou `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestParallelPayload confirmou quatro corpos distintos de 4 MiB em trânsito simultâneo e preservou os bytes. O heap medido em bytes foi de 2175136 antes, 48532504 durante e 1713184 após GC. A alocação acumulada foi de 203052720 bytes incluindo o teste. A amostra intermediária não mede pico. O limite de 64 MiB de crescimento retido é um alerta amplo.

[Código](../../tests/integration/pressure_test.go) · [Reprodução](../../tests/README.md)
