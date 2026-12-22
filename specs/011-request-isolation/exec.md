# Execução — Isolamento concorrente

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../tests/integration/isolation_test.go)

Base local 6461788, Docker Desktop, Go 1.23.

    go test -race ./tests/integration -run TestIsolation

Passou. As 64 requisições simultâneas compartilharam um roteador. Cada resposta conservou o ID, a cópia preservada, o usuário e o marcador sintético. Cada trace remoto manteve a tag do pedido correspondente. O teste usa headers de teste, sem consultar um emissor de tokens.
