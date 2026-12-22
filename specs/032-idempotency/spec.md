# Idempotência avançada

## US1 (P1)

Como mantenedor, quero caracterizar o contrato atual antes de alterar a produção.

## Critério de aceitação

Verificar repetição após 503, ausência de chave e expiração em Redis. Registrar resultados observáveis e limitações sem corrigir desvios nesta entrega.
