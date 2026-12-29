# GW-12 · Recuperação do health check
## US1 (P2)
Como operador quero um comportamento previsível e compatível com os manifests atuais.
## Aceite
GET /hc retorna 200, 500 e novamente 200 quando uma falha aparece e é removida. Preservar JSON e responder a sondagens concorrentes.
Sem alterações nos contratos de mocks ou operações não relacionadas.
