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
