# Execução

- Base `origin/main` 91a7faf. A criação inicial de `rc/1.2.0-rc` disparou o workflow anterior (build 120, sucesso, incluindo latest). Branch preservada. O mantenedor redirecionou este PR à main e definiu major.minor.
- `docker pull wrenchapps/wrench:latest` e `docker run` com docs/examples/hello.yaml, porta local 19090. GET /hello respondeu 200 com {"message":"Hello, GoWrench!"}. Também testado com build 119.
- Em Docker com Go 1.26, `gofmt -w tests/integration/docs_ai_test.go`, `go test -count=1 -v ./tests/integration -run '^TestDocs'` (5 testes) e `go test -v ./...` passaram. Rede desativada, sem serviços externos.
- `actionlint 1.7.7 -shellcheck=""` passou nos três workflows alterados após atualização das actions. Simulação Bash do passo de tags com execução 123 confirmou latest e 123 em main, 1.2-rc.123 em rc/1.2 e 1.2 em v1.2. Rejeitou v1.2.3 e rc/1.2.0-rc.
- Imagem nova e portal dependem do merge na main. Nenhuma versão oficial criada. Guias de versões futuras deverão fixar a imagem correspondente.
- PR 115, base 65ca58a. Sonar indicou SHA ausente e complexidade 17/15. Conferidos SHAs via GitHub, extraída leitura de links. Reexecutados gofmt, actionlint, TestDocs (5 passaram) e go test -v ./... com sucesso. Sem impacto no uso.
