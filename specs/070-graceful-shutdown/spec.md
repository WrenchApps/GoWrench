# GW-10 · Encerramento gracioso
## US1 (P1)
Como operador quero um comportamento previsível e compatível com os manifests atuais.
## Aceite
SIGTERM e SIGINT devem fechar o listener, concluir a resposta 201 em andamento e sair normalmente. Forçar fechamento após SHUTDOWN_TIMEOUT_SECONDS (30 por padrão).
Sem alterações nos contratos de mocks ou operações não relacionadas.
