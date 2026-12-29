# Reprodução
Execute `go test -v ./...` e `go test -run "^$" -bench "Fallback|MapWrites|WriterLookup" -benchmem -cpu=4 -count=5 ./tests/integration ./app/startup/connections`.
