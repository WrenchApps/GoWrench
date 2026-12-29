# Evidências

- Docker golang:1.26, gofmt e `go test -v ./...` passaram, inclusive tests/benchmarks e tests/integration. `go test -race -shuffle=on -count=3 ./...` passou antes da adição do comparador. CI repete com a árvore completa.
- `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` sem achados. Staticcheck v0.8.2 com inherit,SA9003 produziu 19 diagnósticos legados. Comparação PowerShell validada com a saída real do Docker e caminhos locais normalizados. SA4006 e SA9003 ficam para correção separada.
- actionlint v1.7.9 passou nos dois workflows. A regra de main exige test e local. Benchmarks são informativos.
- `go test -p 1 ./app/handlers ./tests/integration -run "^$" -bench . -benchmem -benchtime=350ms -count=5 -cpu=4` em origin/main (91d9a7a) e árvore de trabalho. `go run ./tests/benchmarks` comparou oito cenários completos, maior aumento de tempo +9,5% no streaming. Medição local sujeita a ruído.
- `./tests/load/run.ps1 soak -SoakDuration 30s` passou com 2.935 requisições e zero falhas HTTP. Execução completa de 30 minutos reservada à agenda ou disparo manual após publicação. Integrações externas executadas pelo CI.
- Primeira execução do PR 106 falhou com código 127 por comando PowerShell em Bash. Substituído pelo comando Go acima.
