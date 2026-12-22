# Testes de caracterização

Referência inicial em 2026-12-21 — commit `7972005` com os ajustes locais anteriores de YAML.
Em particular, o segundo mock de `docs/examples/flow.yaml` já tinha recebido `statusCode: 200`.
A versão usada por cada consumidor ainda precisa ser confirmada.

## Executar na raiz com Docker Desktop e PowerShell

Na primeira execução, permita baixar a imagem e os módulos. Os volumes mantêm o cache entre execuções.

```powershell
docker run --rm -v "${PWD}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.23 go test -v ./app/contexts ./tests/integration
```

Com o cache preenchido, repita sem rede e com ordem variável.

```powershell
docker run --rm --network none -v "${PWD}:/src:ro" -w /src -v gowrench-test-mod:/go/pkg/mod -v gowrench-test-build:/root/.cache/go-build golang:1.23 go test -v -shuffle=on -count=3 ./app/contexts ./tests/integration
```

Com Go 1.23 local, use os comandos a partir de `go test`. Para reproduzir uma falha, substitua
`-shuffle=on` por `-shuffle=N` usando o número impresso na execução.

## Interpretar o resultado

- `app/contexts` verifica seleção e preservação de corpo e valores alternativos.
- `tests/integration` usa os dois manifestos da documentação, valida a configuração e exercita o roteador em memória. Não executa o processo principal, arquivos de ambiente, serviço de rede ou integrações externas.
- Para verificar todos os pacotes, use `go test -v ./...`. Na referência inicial, o vet já acusava a condição TLS em `tls_settings.go:36` e o predicado repetido em `api_endpoints_validation.go:24`. Para separar os resultados durante o diagnóstico, `go test -vet=off -count=1 -v ./...` executa os testes sem essas verificações. Mantenha a verificação normal na CI.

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
A tag `external` separa esses casos da execução padrão. Confira os três resultados de
`TestServices` antes da limpeza automática.

- Idempotency — duas requisições com a mesma chave geram uma única chamada ao destino. Uma nova chave gera outra chamada.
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

O caso KnownCreateFailure caracteriza o HTTP 500 observado no create do DynamoDB. Consulte o [resultado](../specs/003-dynamodb/exec.md) antes de interpretar a suíte verde.

Com Go 1.23, execute os pacotes locais ou acrescente estes argumentos ao contêiner Go da primeira seção.

```powershell
go test -race -shuffle=on -count=3 ./app/contexts ./app/startup/token_credentials ./tests/integration
go test ./tests/integration -run '^$' -bench BenchmarkAPI -benchmem -count=3
```

## Comparar revisões

O comparador usa dois commits disponíveis localmente. Ele compila apenas os arquivos versionados de cada revisão e usa os exemplos da árvore atual como entradas comuns. O segundo comando usa os exemplos do primeiro commit e reproduz a regressão de status do mock. A saída diferente de zero sinaliza divergência ou falha na execução.

```powershell
./tests/versions/compare.ps1 -Baseline 9df8b01 -Candidate 7972005
./tests/versions/compare.ps1 -Baseline 9df8b01 -Candidate 7972005 -OriginalExamples
```

Use revisões confiáveis. A comparação inclui código HTTP, Content-Type, X-Flow e corpo. Consulte o [índice de especificações, planos e resultados](../specs/README.md).
