# GoWrench

O GoWrench transforma um arquivo YAML em uma API HTTP. Defina quais requisições aceitar e o que fazer em seguida. Você pode devolver uma resposta fixa, chamar outro serviço ou publicar uma mensagem no Kafka, NATS ou SNS.

## Por onde começar

1. [Sua primeira API](quick-start.md) — retorne JSON em `GET /hello` usando Docker.
2. [Encadear duas actions](flow.md) — veja como uma action entrega o resultado à próxima.
3. [YAML e ambiente](reference.md) — consulte rotas, respostas simuladas e opções de inicialização.

## Da requisição à resposta

Um **endpoint** combina método e rota. Uma **action** executa uma operação. Um **fluxo** executa várias actions em ordem. O corpo atual, o status e os cabeçalhos passam pela cadeia até o GoWrench enviar a resposta HTTP.

Quando habilitados, autorização, limite de requisições e idempotência vêm antes das actions. Uma recusa ou resposta em cache pode evitar a execução das operações.

[Solução de problemas](troubleshooting.md) · [GitHub](https://github.com/WrenchApps/GoWrench) · [Apache 2.0](https://github.com/WrenchApps/GoWrench/blob/main/LICENSE)
