# Execução — Observabilidade

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../tests/integration/observability_test.go)

Base local 6461788, Docker Desktop, Go 1.23.

    go test ./tests/integration -run TestObservability

Passou em memória. Para 200, o span da action tem o span HTTP como pai. Para 401, apenas o span HTTP foi encerrado. Em ambos os casos houve um ponto de duração com rota, método e status correspondentes. Não foi encontrado o marcador sintético da credencial nos atributos inspecionados. Não foi exercitado um coletor remoto.
