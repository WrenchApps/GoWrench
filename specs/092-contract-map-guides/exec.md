# Execução
Base f212400. Spec Kit setup-plan, setup-tasks e check-prerequisites -Json -RequireTasks -IncludeTasks concluídos. Backlog CM01–CM08 pendente, sem alteração de runtime.
Em Docker golang:1.26 na raiz:
- gofmt -w tests/integration/docs_test.go
- go test -count=1 -v ./tests/integration -run '^TestDocsExpressions$' passou com vazio, ausência e null.
- go test -count=1 -v ./tests/integration -run '^TestDocs' passou incluindo TestDocsAIIndex, navegação e exemplos.
- go test -v ./... passou com 101 testes de topo aprovados, parte em cache. TestStorage e TestStorageS3Example ignorados. Integração executada sem cache.
- git diff --check passou. Rota testada com httptest na RC. Imagem latest do tutorial não executada.
