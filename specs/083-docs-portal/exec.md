# Validação · GW-51 a GW-60

Base dbf2d8f. Sem mudança no runtime. 14 páginas por idioma mais menu. 218 caminhos gerados de tags YAML. Catálogo de 12 actions e 14 manifestos compartilhados.

- Docker Go 1.26.12, gofmt, `go test -v ./...` e `go test -race -shuffle=on -count=3 ./tests/integration -run TestDocs` passaram. TestDocsNavigation, TestDocsExamples, TestDocsRecipes e TestDocsFields executados.
- `./tests/external/run.ps1 dynamodb` passou com DocumentedCreate, incluindo 201 e 409. Os modelos de integração restantes têm validação de configuração sem usar credenciais reais. A cota por minuto exige requestsPerSecond negativo.
- `go build -o /tmp/gw ./app/cmd` e curl em Docker sem rede externa. A execução na raiz carregou .ENV e substituiu PATH_FILE_CONFIG, levando a uma falha de inicialização com arquivo ausente. Documentada a precedência. Fora da raiz, com diretório isolado, hello, flow, http-limits, transform e encode devolveram os corpos esperados.
- `node --check docs/config.js` passou. Hook de troca de idioma verificado nas 28 rotas. A política do ambiente bloqueou a prévia Chrome headless. Layout e busca interativa pendentes de inspeção visual.
- `git diff --check` sem erros. O novo passo do job obrigatório test roda os testes do portal sem cache.
- O primeiro SonarCloud recusou o script de busca sem integridade. Fixadas versões e verificadas somas SHA-384 dos quatro recursos CDN. Separadas rotinas de índice e navegação. Suíte Go repetida após a alteração.
