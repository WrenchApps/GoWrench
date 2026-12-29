# GW-11 · Cancelamento HTTP
## US1 (P1)
Como operador quero um comportamento previsível e compatível com os manifests atuais.
## Aceite
Quando o cliente desconecta, o destino HTTP deve observar o cancelamento antes de um segundo. Manter o trace e a finalização de idempotência.
Sem alterações nos contratos de mocks ou operações não relacionadas.
