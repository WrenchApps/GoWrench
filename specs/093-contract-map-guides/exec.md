# Execução
Base f212400. Spec Kit setup-plan, setup-tasks e check-prerequisites -Json -RequireTasks -IncludeTasks concluídos. Backlog CM01–CM08 pendente, sem alteração de runtime.
Em Docker golang:1.26 na raiz:
- gofmt -w tests/integration/docs_test.go
- go test -count=1 -v ./tests/integration -run '^TestDocsExpressions$' passou com vazio, ausência e null.
- go test -count=1 -v ./tests/integration -run '^TestDocs' passou incluindo TestDocsAIIndex, navegação e exemplos.
- go test -v ./... passou com 101 testes de topo aprovados, parte em cache. TestStorage e TestStorageS3Example ignorados. Integração executada sem cache.
- git diff --check passou. Rota testada com httptest na RC. Imagem latest do tutorial não executada.

## Catálogo de exemplos · base b16adda
- Auditoria isolada com go test -overlay=/tmp/o.json -count=1 -v ./tests/integration -run ^TestRootAudit em Docker, teste temporário sem alterações nos fixtures. Para cada configApp*.yaml, leitura com KnownFields(true), ParseMapToApplicationSetting, install, cfg.Valid e validação cruzada exceto DynamoDB. Sem interpolar ambiente nem iniciar serviços.
- 17/17 falham na leitura estrita por version na raiz. Também apareceram contentType, mapFixedHeaders e mapRequestHeaders em posições desconhecidas. A carga comum aceitou os 17. cfg.Valid falhou em configApp.yaml, configAppRateLimit.yaml e configApp_map_flow.yaml. Validação cruzada falhou em configAppTls.yaml. Correções reservadas a EX01.
- gofmt -w tests/integration/docs_test.go e go test -count=1 -v ./tests/integration -run '^TestDocs' passaram. TestDocsExamples aprovou os 18 YAML publicados, com exceção da etapa cruzada de DynamoDB. TestDocsRecipes e TestDocsExpressions cobriram as seis rotas locais com httptest. TestDocsExampleCatalog, TestDocsNavigation e TestDocsAIIndex passaram.
- go test -v ./... passou com 102 testes de topo aprovados, parte em cache. TestStorage e TestStorageS3Example ignorados. Sem verificação ponta a ponta de serviços externos ou da imagem latest.

## CM01–CM08 · implementação no PR 121
Sincronização com c9691ef de rc/1.2. Spec movida de 092 para 093 por colisão com gateway-security. Estes resultados substituem o escopo inicial somente documental. Spec Kit check-prerequisites -Json -RequireTasks -IncludeTasks passou.
- gofmt -w nos arquivos Go alterados. GW_UPDATE_FIELDS=1 go test -count=1 ./tests/integration -run TestDocsFields regenerou o índice. TestDocsExampleCatalog apontou três YAML de segurança novos na RC. Corrigidos os dois catálogos.
- TestContractOperations reproduziu whenEquals com bodyContext sem efeito. Corrigido e retestado com e sem prefixo. TestContractStartup lança subprocessos e verifica saída 1 antes do serviço iniciar para cinco mapas inválidos. TestContractBeforeUpstream comprova zero chamadas no erro e seleção antes da chamada válida, com condição por status na volta.
- go test -count=1 -v ./tests/integration -run '^TestDocs' passou com 22 exemplos, TestDocsOperations e TestDocsAIIndex. go test -v ./... passou em Docker Go 1.26, 129 testes de topo aprovados (parte em cache), TestStorage e TestStorageS3Example ignorados.
- go test -race -count=2 -shuffle=on ./app/contexts ./app/cmd ./tests/integration -run 'Contract|Math|Mapped|Expression|Fallback|Operations' passou.
- go build -o /tmp/wrench ./app/cmd em contêiner sem rede externa. A primeira execução na raiz leu configuração de ambiente local apontando para YAML ausente e falhou em LoadAwsSecrets. Falha de startup por arquivo inexistente fora do escopo. Em /tmp, com PATH_FILE_CONFIG=/src/docs/examples/operations.yaml, /hc e POST /summary funcionaram. HTTP 200 com total 0.3 e média 0.15. HTTP 500 com preço inválido, log com mapa, operação, campo e índice sem o valor. Nenhuma imagem publicada.
