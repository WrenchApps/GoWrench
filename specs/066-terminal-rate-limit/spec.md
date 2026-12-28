# GW-05 · Bloqueio após limite excedido
## US1 (P1)
Como operador quero impedir efeitos após esgotar a cota da rota, inclusive em actions de recuperação.
## Aceite
Com rateLimitId: once, burstLimit: 1 e uma requisição por minuto, a segunda chamada recebe 429, Retry-After e corpo text/plain rate limit exceeded. Nenhuma action extra mesmo com runEvenIfFlowHasError: true. Preservar recuperação após falha do destino.
Manter a política atual para falhas de comunicação com Redis e os limites configurados.
