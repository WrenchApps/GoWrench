# Idempotência entre réplicas

## US1 (P1)

Como mantenedor, quero detectar regressões antes de atualizar instalações existentes.

## Aceitação

Enviar a mesma chave a dois processos em paralelo e verificar respostas e uma única chamada ao destino. Registrar desvios sem alterar o comportamento de produção.
