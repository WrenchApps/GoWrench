# Execução — Fluxo extenso

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`go test -v ./...` passou em modo de caracterização. Também passou `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestOrderJourney/confirmed verificou seis etapas ordenadas, método POST e ID de cada corpo. A cotação inicial foi preservada sem substituir o pedido e reutilizada na URL de confirmação. O mapa final removeu o campo interno. O mesmo cenário cobre a jornada da spec 052.

[Código](../../tests/integration/journey_test.go) · [Reprodução](../../tests/README.md)
