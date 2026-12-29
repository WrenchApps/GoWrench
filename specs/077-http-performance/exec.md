# Execução GW-24 a GW-30

Base fee2717. Docker Linux Go 1.26.12, sem rede externa. Mesmo diretório e contêiner golang:1.26. Para reproduzir a base, adicionar apenas tests/integration/performance_test.go desta revisão à base. BenchmarkStreamingPayload existe apenas na candidata.

`go test ./tests/integration -run '^$' -bench . -benchmem -benchtime=750ms -count=3 -cpu=4`

Medianas independentes de três amostras. B/op são bytes alocados cumulativamente, incluindo httptest, sem medir memória residente. Os cenários de proxy fazem ida e volta de 4 MiB por HTTP local, verificando todos os bytes. O recorder retém a resposta inteira inclusive no teste de streaming.

| Cenário | ns/op base | ns/op novo | B/op base | B/op novo | alocações base | alocações novas |
|---|---:|---:|---:|---:|---:|---:|
| API hello | 6218 | 5779 | 9184 | 8631 | 56 | 49 |
| API flow | 7259 | 6549 | 9553 | 9000 | 65 | 58 |
| Health | 3231 | 2810 | 3059 | 2665 | 31 | 27 |
| Cinco expressões | 24860 | 2321 | 19940 | 1232 | 264 | 35 |
| order.id | 2258 | 30.19 | 2888 | 0 | 26 | 0 |
| Proxy padrão | 9793743 | 9248443 | 24310936 | 18534552 | 462 | 421 |
| Proxy streamResponse comparado ao padrão anterior | 9793743 | 7951538 | 24310936 | 13070088 | 462 | 401 |

Amostra local curta, sem garantia de latência em produção. Medição conjunta das mudanças. A entrada continua validada integralmente. O buffer usa Content-Length apenas como sugestão até 4 MiB depois de receber os primeiros 32 KiB. O cache de expressões retém apenas o último objeto de até 64 KiB por pedido. Mapas e listas devolvidos são copiados para evitar mutação cruzada. Não há cache do resultado de /hc.

## Validação
- gofmt, `go test -v ./...` e `git diff --check` passaram. TestClientPool, TestBodyLookupIsolation, TestLookup, TestHealthStartup, TestHTTPLimits, TestResilience, TestStreamingProxy, TestStreamingValidation e TestProxyResources executaram. Pacote histórico app/manifest sem testes ativos.
- `go test -race -shuffle=on -count=3 ./app/clients/http ./app/contexts ./app/json_map ./app/cross_validation ./app/handlers ./app/startup ./app/startup/token_credentials ./tests/integration` passou nos sete pacotes com testes. Validação cruzada exercitada em integração.
- `./tests/external/run.ps1 core` passou em TestServices e TestCombinedPolicies com Redis e NATS.
- Para rollback, retirar streamResponse. Não ativar para clientes que dependem de 502 em respostas truncadas após envio dos headers.
