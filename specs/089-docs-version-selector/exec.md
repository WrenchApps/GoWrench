# Execução
- `node --check docs/config.js` e `node --test tests/docs/version-selector.test.cjs` passaram (2 casos com portal simulado).
- Edge headless em servidor local confirmou o menu latest e destinos de idioma em /pt-br/releases e /actions.
- `go test -count=1 -v ./tests/integration -run '^TestDocs'` em Docker passou (5 testes).
- Apenas latest publicado atualmente. Para incluir outro portal, cadastrar nome, raiz e rotas em docVersions. Nenhuma versão criada.
- T004 — actionlint 1.7.7 no regression.yaml e cinco TestDocs passaram. Expressão verificada em Node com sete casos simulados de PR, push, agendamento e execução manual em main e RC. Sem execução real na RC.
