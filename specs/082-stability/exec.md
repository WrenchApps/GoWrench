# Evidências · GW-46 a GW-50

## Recursos e regressão

- Antes, `TestManifestDescriptorLimit` falhou com `too many open files` em subprocesso Linux com limite de 64 descritores e 101 leituras. Após os.ReadFile, passou inclusive no caminho de arquivo ausente.
- gofmt e `go test -v ./...` passaram, incluindo TestCalculatedFallback, TestMapWritePaths e TestConcurrentWriters. TestMapWritePaths também passou antes das mudanças.
- `go test -race -shuffle=on -count=3 ./app/startup ./app/startup/connections ./app/contexts ./app/json_map ./tests/integration` passou.

## Medianas locais

Docker Go 1.26. Base extraída com `git archive 8e76d6e`, com os mesmos arquivos map_performance_test.go e writer_benchmark_test.go copiados para os respectivos pacotes. Uma tentativa preliminar sem docs/examples foi descartada. Em ambas as árvores, `go test -p 1 ./app/handlers ./tests/integration ./app/startup/connections -run "^$" -bench . -benchmem -benchtime=350ms -count=5 -cpu=4`. Comparação por `go run ./tests/benchmarks base.txt current.txt`.

Cenário | ns/op antes → depois | B/op | alocações/op
---|---|---|---
Fallback | 1005 → 898 | 272 → 192 | 18 → 16
MapWrites | 129,5 → 66,21 | 64 → 0 | 2 → 0
WriterLookup | 25,72 → 23,71 | 0 → 0 | 0 → 0
API/flow | 6345 → 6103 | 9000 → 9000 | 58 → 58
API/hello | 5453 → 5334 | 8631 → 8631 | 49 → 49
Circuit | 84,7 → 84,96 | 0 → 0 | 0 → 0
Expressions | 2298 → 2318 | 1232 → 1232 | 35 → 35
Health | 2701 → 2673 | 2665 → 2665 | 27 → 27
LargePayload | 9210536 → 9027594 | 18533315 → 18534935 | 421 → 422
Lookup | 30,79 → 30,90 | 0 → 0 | 0 → 0
StreamingPayload | 8152087 → 8200864 | 12951494 → 12939344 | 400 → 400

Resultados locais sujeitos a ruído. MapWrites usa caminhos já existentes. WriterLookup mede cache aquecido em paralelo, sem rede. No primeiro PR o CI marca os três novos cenários como adicionados. Comparações automáticas passam a incluí-los nas próximas revisões.
