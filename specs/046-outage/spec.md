# Operações durante indisponibilidade

## US1 (P1)

Como mantenedor, quero detectar regressões antes de atualizar instalações existentes.

## Aceitação

Parar Redis, NATS e Kafka, iniciar operações ainda sem os serviços e verificar status e entregas após retorno. Registrar desvios sem alterar o comportamento de produção.
