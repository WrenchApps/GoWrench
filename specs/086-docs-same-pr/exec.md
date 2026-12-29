# Evidências
- Nova action exige catálogo e exemplos aplicáveis nos dois idiomas. Correção de status HTTP exige revisar as respostas documentadas. Refatoração sem impacto requer apenas indicar isso no PR.
- Docker Go 1.26, `go test -count=1 -v ./tests/integration -run '^TestDocs'` passou em Navigation, Examples, Recipes e Fields.
- A regra é de processo. O CI existente valida o conteúdo do portal. A avaliação de impacto permanece com quem implementa e revisa a mudança.
