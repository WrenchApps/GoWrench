# Execução — Idempotência simultânea

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../tests/external/services_test.go)

Base local 6461788, Docker Desktop, Go 1.23.

    ./tests/external/run.ps1 core

Passou no grupo core. Com a conexão Redis inicializada, quatro POSTs com a mesma chave devolveram 201 e o mesmo corpo. O destino recebeu uma chamada. Outra chave causou a segunda chamada. O cenário não mede concorrência durante a inicialização do cliente.
