# Testes de caracterização

Referência inicial em 2026-12-21 — commit `7972005` com os ajustes locais anteriores de YAML.
Em particular, o segundo mock de `docs/examples/flow.yaml` já tinha recebido `statusCode: 200`.
A versão usada por cada consumidor ainda precisa ser confirmada.

## Executar na raiz com Docker Desktop e PowerShell

Na primeira execução, permita baixar a imagem e os módulos. Os volumes mantêm o cache entre execuções.

```powershell
docker run --rm -v "${PWD}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.26 go test -v ./app/contexts ./tests/integration
```

Com o cache preenchido, repita sem rede e com ordem variável.

```powershell
docker run --rm --network none -v "${PWD}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.26 go test -v -shuffle=on -count=3 ./app/contexts ./tests/integration
```

Com Go 1.26 local, use os comandos a partir de `go test`. Para reproduzir uma falha, substitua
`-shuffle=on` por `-shuffle=N` usando o número impresso na execução.

## Interpretar o resultado

- `app/contexts` verifica seleção e preservação de corpo e valores alternativos.
- `tests/integration` usa os dois manifestos da documentação, valida a configuração e exercita o roteador em memória. Não executa o processo principal, arquivos de ambiente, serviço de rede ou integrações externas.
- Para verificar todos os pacotes com as verificações padrão do Go, use `go test -v ./...`. Os testes de manifesto cobrem os tipos de certificado TLS e as referências de actions em proxies.

Ao detectar divergência, registre a versão, a entrada e a diferença observada antes de modificar as expectativas. Use somente dados fictícios.

## Integrações locais

O pacote `tests/integration` também verifica combinação e interpolação de YAML, mapas em objetos
e listas, chamadas HTTP, proxy, recuperação após 503 e autenticação. Os destinos HTTP e o emissor
JWKS usam loopback. As chaves de teste são geradas em memória.

Para verificar concorrência com o cache preenchido, acrescente `-race` ao comando Docker de teste.

## Redis e NATS com Docker Compose

Na raiz, com Docker Desktop em modo Linux e PowerShell, execute

```powershell
./tests/external/run.ps1
```

O script prepara o cache de compilação e inicia uma rede interna sem portas publicadas.
A tag `external` separa esses casos da execução padrão. Confira os resultados de
`TestServices` antes da limpeza automática.

- Idempotency — duas requisições com a mesma chave geram uma única chamada ao destino. Uma nova chave gera outra chamada.
- ConcurrentIdempotency — quatro chamadas simultâneas compartilham um único resultado no destino. Uma nova chave cria outro pedido.
- RedisClientClosed — a aplicação retorna 500 quando o cliente do limitador já foi fechado.
- Redis — a primeira requisição recebe 200 e a seguinte recebe 429 com Retry-After.
- NATS — um assinante independente confirma o conteúdo enviado pela action que devolveu 204.

Os contêineres e a rede são removidos ao final. Os volumes externos de módulos e compilação
são reutilizados. A suíte exercita os handlers em memória com Redis e NATS reais, sem iniciar
o binário de produção ou carregar os arquivos de ambiente do projeto.

## Demais grupos de regressão

Cada comando externo cria seu próprio projeto Compose. As imagens e módulos podem exigir internet na preparação. As suítes usam redes internas, sem publicar portas no host. Use PowerShell 7 na raiz.

```powershell
./tests/external/run.ps1 kafka
./tests/external/run.ps1 dynamodb
./tests/external/run.ps1 sns
```

`TestDynamoDB` exige criação condicional, conflito concorrente, atualização, upsert, paginação, chaves compostas, corpo preservado e exclusão em tabelas descartáveis. Consulte a [correção 069](../specs/069-dynamodb-crud/exec.md).

Com Go 1.26, execute os pacotes locais ou acrescente estes argumentos ao contêiner Go da primeira seção.

```powershell
go test -race -shuffle=on -count=3 ./app/handlers ./app/cross_funcs ./app/contexts ./app/startup/token_credentials ./tests/integration
go test ./tests/integration -run '^$' -bench BenchmarkAPI -benchmem -count=3
```

## Comparar revisões

O comparador usa dois commits disponíveis localmente. Ele compila apenas os arquivos versionados de cada revisão e usa os exemplos da árvore atual como entradas comuns. O segundo comando usa os exemplos do primeiro commit e reproduz a regressão de status do mock. A saída diferente de zero sinaliza divergência ou falha na execução.

```powershell
./tests/versions/compare.ps1 -Baseline 9df8b01 -Candidate 7972005
./tests/versions/compare.ps1 -Baseline 9df8b01 -Candidate 7972005 -OriginalExamples
```

Use revisões confiáveis. A comparação inclui código HTTP, Content-Type, X-Flow e corpo. Consulte o [índice de especificações, planos e resultados](../specs/README.md).

## Concorrência, entradas inesperadas e OpenTelemetry

Use Go 1.26 ou o contêiner da primeira seção. A suíte normal inclui as sementes de fuzzing.
Para gerar entradas novas por cinco segundos em cada alvo, use PowerShell na raiz.

```powershell
go test -race -shuffle=on -count=3 ./tests/integration
go test ./app/contexts -run '^$' -fuzz '^FuzzPreservedBody$' -fuzztime=5s -parallel=2
go test ./app/contexts -run '^$' -fuzz '^FuzzActionManifest$' -fuzztime=5s -parallel=2
```

O teste de isolamento dispara 64 chamadas sobre uma cadeia compartilhada. As verificações de
telemetria usam coletores em memória. Para verificar os clientes Redis e Kafka fechados, rode
os grupos externos core e kafka. A suíte usa somente os clientes das instâncias descartáveis.

## Compatibilidade e limites HTTP

TestLegacy exige 200 no fluxo original de 9df8b01 e preserva o status anterior
quando mirrorBody omite statusCode. TestResilience exige 502 para conexão recusada
e leitura incompleta da resposta externa. TestHTTPLimits cobre limites globais e
por endpoint, prazo externo e falhas de leitura da entrada.

```powershell
docker run --rm --network none -v "${PWD}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.26 go test -count=1 ./tests/integration -run 'TestLegacy|TestResilience|TestHTTP|TestInvalidHTTP'
```

## Carga com k6

Execute na raiz com Docker Desktop e PowerShell 7. O script compila o servidor, inicia
uma rede interna e usa o exemplo flow.yaml. O comando padrão roda apenas smoke.

```powershell
./tests/load/run.ps1 smoke
./tests/load/run.ps1 all
```

| Perfil | Usuários virtuais | Duração |
| --- | --- | --- |
| smoke | 1 | 5 s |
| load | 10 | 20 s |
| stress | até 60 | 25 s |
| spike | até 80 | 10 s |
| soak | 5 | 5 min |

Também é possível passar o nome de qualquer perfil separadamente. A carga mede tempo HTTP,
taxa de requisições e erros. Cada resposta deve trazer status 200, X-Flow igual a complete
e a saudação original. Os perfis não são executados automaticamente em PRs. O ensaio de
cinco minutos é curto e não comprova ausência de vazamentos em produção.

## Cobertura

O job coverage do workflow Regression gera o artefato go-coverage com os arquivos abaixo.
Para reproduzir com Go local, execute na raiz.

```powershell
go test -coverpkg=./app/... -coverprofile=coverage.out ./app/... ./tests/integration
go tool cover -func=coverage.out > coverage.txt
go tool cover -html=coverage.out -o coverage.html
```

O percentual mede instruções dos pacotes de app atingidas pelos testes locais. Exclui os
serviços externos e os perfis do k6. Não há percentual mínimo para aprovação.

## Diagnóstico das regressões 020, 025 e 031

Para a regressão 020, execute `go test -v ./tests/integration -run 'TestContractSequence|TestMath'`.
A suíte padrão verifica o HTTP 500, a mensagem e a ausência de chamadas ao destino
quando o cálculo falha no mapa de entrada. Veja a [correção 068](../specs/068-contract-math-errors/exec.md).

Para a regressão 025, execute `./tests/external/run.ps1 core`. A suíte padrão exige
429 com `Retry-After` e uma única chamada ao destino, inclusive em fluxos com
recuperação e idempotência. Veja a [correção 066](../specs/066-terminal-rate-limit/exec.md).

Para verificar a recuperação de /hc no cenário 031 e a atualização de erros de credenciais,
execute `go test -race ./app/startup ./app/startup/token_credentials`. A suíte padrão exige
que a próxima consulta retorne 200 assim que o erro deixar de existir.

## Cenários de produção 032 a 042

A suíte local cobre rotação de JWKS, cancelamento, payload binário, precisão numérica,
datas, Unicode, uso de recursos e encerramento com SIGTERM (Linux). O benchmark inclui
o custo do servidor local e da captura da resposta. Execute a partir da raiz.

```powershell
go test -v ./...
go test ./tests/integration -run '^$' -bench '^BenchmarkLargePayload$' -benchmem
./tests/external/run.ps1 core
./tests/external/recovery.ps1
```

O grupo core verifica expiração e repetição de pedidos com chaves iguais, ausentes e
prefixadas por consumidor. O script recovery cria um projeto Compose isolado, interrompe
Redis, NATS e Kafka e verifica as operações após a volta dos serviços com o mesmo roteador.
O workflow de regressão roda esse script após Kafka. A partir da spec 046, o teste também envia pedidos durante a parada.

Os testes registram inclusive comportamentos indesejados. Consulte o [índice de
execuções](../specs/README.md) para interpretar respostas compartilhadas entre consumidores,
rejeição da chave nova, falhas de data, arredondamento e interrupção de requisições.

## Cenários críticos 043 a 052

Rode os comandos a partir da raiz. O grupo core valida autenticação, cache, limite e mapas
no mesmo endpoint. A suíte local inclui uma jornada de seis ações e quatro uploads
simultâneos de 4 MiB.

```powershell
go test -v ./...
go test -race -shuffle=on -count=3 ./app/handlers ./app/cross_funcs ./app/contexts ./app/startup/token_credentials ./tests/integration
./tests/external/run.ps1 core
./tests/external/cluster.ps1
./tests/external/recovery.ps1
```

O script cluster precisa do commit `9df8b01` no histórico Git. Ele compila a revisão
anterior, o código do diretório atual e um binário com detector de corrida. Os processos
compartilham somente o Redis de teste e um destino HTTP local. UnknownResult verifica a chave enviada ao destino, o 409 entre réplicas e a expiração da janela opcional. LostResponse aguarda a expiração do lock após a perda de resposta. LockExpiry mantém o destino ocupado por mais de 20 s e exige 409 para a tentativa concorrente. LostOwnership e ForeignLock simulam troca de proprietário com e sem recibo novo. A comparação nos dois sentidos
cobre o manifesto de pedidos da suíte. Versões de clientes podem ser diferentes.

Na inicialização concorrente, qualquer relatório de corrida reprova o teste.
O cenário exige oito respostas 201 com um efeito por ID. Para verificar o
compartilhamento por conexão em memória, rode `go test -race ./app/cross_funcs`.

O script recovery aguarda a parada dos contêineres descartáveis e inicia pedidos antes
de reativá-los. A leitura no Kafka confere a mensagem enviada durante a parada. Para
NATS, o contador do servidor confirma a entrada após a reconexão. Esse contador não
comprova entrega a um assinante durante a interrupção.

## Testes obrigatórios para merge

A [regra main-required-tests](https://github.com/WrenchApps/GoWrench/rules/30259595) protege a
`main` e exige uma branch atualizada. Todos os sete checks abaixo devem vir do GitHub Actions.

| Workflow | Jobs obrigatórios |
| --- | --- |
| CI | `test` |
| Regression | `local`, `coverage`, `external (core)`, `external (kafka)`, `external (dynamodb)`, `external (sns)` |

Falha, cancelamento, espera e ausência de um check impedem o merge. Os sete jobs são
incondicionais em PRs. Mantenha essa propriedade porque o [GitHub aceita também
resultados skipped e neutral](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-protected-branches/about-protected-branches#require-status-checks-before-merging).
A regra não exige percentual mínimo de cobertura. Licença e SonarCloud ficam fora desse conjunto.

Ao incluir ou renomear jobs de teste, atualize também os contextos na regra do GitHub.
O YAML sozinho não altera a proteção. Para renomear, publique primeiro o novo nome ao lado
do antigo e só retire o antigo após atualizar a regra.


## Qualidade contínua

Em PRs, pushes na `main` e em `rc/*` e segundas às 04h17 UTC, `test` roda a suíte Go, govulncheck e Staticcheck. `local` roda `go test -race -shuffle=on -count=3 ./...` e fuzz. As integrações externas ficam na matriz Docker. Qualquer diagnóstico de `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 "-checks=inherit,SA9003" ./...` reprova o CI.

DynamoDB e NATS verificam o cancelamento antes de iniciar a operação. O prazo do cliente limita chamadas ao DynamoDB e a espera pela confirmação do JetStream (até cinco segundos). Cancelar não desfaz uma mensagem ou escrita já aceita. O registro de idempotência continua independente da conexão HTTP.

O job `benchmarks` roda apenas em PRs destinados à `main` e em pushes, agendamentos ou execuções manuais na `main`. PRs para `rc/*` e execuções nessas branches mantêm os demais jobs sem rodar benchmarks.

O resumo de `benchmarks` compara cinco amostras por revisão no mesmo runner. A base é o alvo do PR, o SHA anterior do push ou o primeiro pai em execuções agendadas e manuais. Um aumento superior a 10% na mediana de ns/op, B/op ou allocs/op gera aviso. Confira os dados brutos no artefato (até 90 dias) e repita a medição antes de concluir que houve regressão.

O soak semanal usa cinco usuários por 30 minutos. Para repetir, marque `soak` em Run workflow de Regression ou rode `./tests/load/run.ps1 soak -SoakDuration 30m`. Sem o parâmetro, o teste local dura cinco minutos.

## Portal de configuração · GW-51 a GW-60

Execute `go test -count=1 -v ./tests/integration -run '^TestDocs'` na raiz. Ao incluir
uma receita, salve o YAML em `docs/examples`, publique o mesmo bloco nos dois idiomas e
adicione uma verificação HTTP em `TestDocsRecipes` para cenários locais. Para DynamoDB,
execute também `./tests/external/run.ps1 dynamodb`. O teste DocumentedCreate usa a tabela
descartável do serviço. Os demais modelos externos passam por validação de configuração.

Quando mudar tags YAML, regenere o índice com `GW_UPDATE_FIELDS=1 go test -count=1 ./tests/integration -run '^TestDocsFields$'` em Bash e revise os dois arquivos fields.md. No PowerShell, defina `$env:GW_UPDATE_FIELDS='1'` antes do comando Go e remova a variável após a geração. Para visualizar o portal, execute `python -m http.server 3000 --bind 127.0.0.1 --directory docs` e abra `http://127.0.0.1:3000/#/pt-br/`.

## Object Storage

Na raiz, com Docker Desktop e porta 9000 livre dentro do contêiner, execute em PowerShell ou Bash.

```bash
docker run --rm -v "${PWD}:/src" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.26 sh tests/storage/build-minio.sh /go/pkg/mod/minio-test
docker run --rm -v "${PWD}:/src" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.26 sh tests/storage/run.sh /go/pkg/mod/minio-test
```

O primeiro comando compila uma versão fixa do MinIO. O segundo cria o servidor em loopback com credenciais descartáveis, executa o contrato dos três providers e troca a conexão da mesma action HTTP. Use GW_TEST_MINIO apenas em um ambiente de teste descartável.
