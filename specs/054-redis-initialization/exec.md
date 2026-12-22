# Execução — GW-01

Base d10f626. Docker Desktop, Go 1.23 Linux. [Plano](plan.md) · [Tarefas](tasks.md)

## Reprodução

- `go test -race -count=1 ./app/cross_funcs` falhou no mapa RedSync em red_func.go, linhas 15, 16, 19 e 28.
- Depois da primeira correção, `./tests/external/cluster.ps1` detectou outra disputa na mesma jornada, em GetHttpClient. O teste `go test -race -run TestTLSAndSignature ./tests/integration` reproduziu a corrida no mapa e na alteração de InsecureSkipVerify sobre a configuração compartilhada. O plano foi ampliado para isolar as duas criações de cliente e clonar a configuração TLS por opção.

## Validação final

- `gofmt -w` nos arquivos Go tocados e `go test -v ./...` passaram. O arquivo histórico de manifest não tem testes ativos.
- `go test -race -count=100 ./app/cross_funcs` passou para 32 acessos e duas conexões por repetição. O teste local verifica identidade sem fazer I/O.
- `go test -race -run TestTLSAndSignature ./tests/integration` passou com 16 acessos e dois modos de verificação no mesmo ID de certificado.
- `go test -race -shuffle=on -count=3 ./app/cross_funcs ./app/clients/http ./app/contexts ./app/startup/token_credentials ./tests/integration` passou. O cliente HTTP é exercitado pela integração.
- `./tests/external/run.ps1 core` passou nos grupos TestServices e TestCombinedPolicies.
- `./tests/external/cluster.ps1` passou nos cinco cenários. ColdStart exige oito respostas 201 e um efeito por pedido sem exceção para corridas. Réplicas e cache entre versões passaram. O panic de transporte e as duplicações das specs 045 e 047 permanecem reproduzíveis.
- `actionlint regression.yaml` passou na versão 1.7.7.

Nenhuma alteração de YAML, duração do lock ou chave de cache. As travas locais protegem apenas a criação e consulta das instâncias. A execução cobre as configurações de teste, sem simular todas as instalações.
