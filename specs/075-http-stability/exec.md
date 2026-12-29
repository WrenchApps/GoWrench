# Execução 075
Base d274e51. Docker Linux Go 1.23, sem Object Storage. Um único PR para GW-15 a 19 e 31.

- Antes, `GOWRENCH_STRICT_REGRESSION=1 go test -count=1 -run TestLegacy ./tests/integration` falhou na validação do exemplo histórico 9df8b01. O teste atual verifica o fluxo sem alterar o YAML e cobre herança de 201, status explícito, expressão inválida e validação do mock comum.
- Antes dos limites, `go test -count=1 -run 'TestLegacy|TestHTTPLimits|TestInvalidHTTPConfig' ./tests/integration` mostrou entrada e saída excessivas com 200, leitura parcial com 200, destino lento sem prazo e opções inválidas aceitas.
- Após gofmt, passaram `go test -count=1 -v ./...` e, após incluir credenciais e exemplo, `go test -v ./...`. Executaram TestLegacy, TestHTTPLimits, TestInvalidHTTPConfig, TestHTTPServerConfig, TestCredentialHTTPLimits e TestHTTPExample. app/manifest não contém casos ativos.
- `go test -race -count=1 ./app/cmd ./app/handlers ./app/clients/http ./app/startup/token_credentials ./tests/integration` passou. Cliente exercitado via integração. `./tests/external/run.ps1 core` passou em TestServices e TestCombinedPolicies.
- Verificamos os campos do servidor e o prazo do cliente em loopback. Não simulamos todos os prazos de rede em produção. Os corpos continuam em memória até o limite configurado. Para reverter as opções, remova os blocos http do serviço e das rotas. Para voltar a uma versão anterior, reponha o status explícito nos mocks.

No [job test do primeiro commit](https://github.com/WrenchApps/GoWrench/runs/162171677354) o DialTimeout da sonda recebeu ECONNRESET durante SIGTERM. Após repetir essa condição transitória até observar ECONNREFUSED, passaram gofmt, `go test -count=30 -run '^TestShutdownInFlight$' ./app/cmd` e `go test -v ./...`.
