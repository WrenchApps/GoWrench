# Expiração do lock

## US1 (P1)

Como mantenedor, quero detectar regressões antes de atualizar instalações existentes.

## Aceitação

Manter a primeira chamada aberta até expirar o lock real e verificar a segunda execução e o resultado em cache. Registrar desvios sem alterar o comportamento de produção.
