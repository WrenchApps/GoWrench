# Execução — Jornada de pedido

Base `ac039cf`, Go 1.23 em Docker. Formatação com `gofmt -w`.
`go test -v ./...` passou em modo de caracterização. Também passou `go test -race -shuffle=on -count=3 ./app/contexts ./app/startup/token_credentials ./tests/integration`.

TestOrderJourney obteve 201 com recibo público após seis etapas. A recusa de estoque respondeu 409 na segunda etapa e a recusa de pagamento respondeu 402 na quarta. A lista de chamadas confirmou a ausência de etapas posteriores. Os serviços de negócio são locais e simulados. Não há comprovação de compensação de reservas.

[Código](../../tests/integration/journey_test.go) · [Reprodução](../../tests/README.md)
