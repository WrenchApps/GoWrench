# Estabilidade HTTP | GW-15 a 19 e 31
## US1 P1 — Consumir manifestos antigos
O fluxo 9df8b01 deve retornar 200, saudação e X-Flow. Assumimos que mirrorBody sem status preserva o atual. Status explícito prevalece e continua obrigatório para outros mocks.
## US2 P1 — Proteger a entrada
Com service.http.maxRequestBodySize de 4B, aceitar quatro bytes e rejeitar cinco com 413, mesmo sem Content-Length. Falha de leitura encerra com 500. Nenhuma action deve receber corpo parcial.
## US3 P1 — Limitar espera e respostas
Operadores podem limitar leitura de headers, leitura, escrita e ociosidade do servidor. Com requestTimeout de 100ms, a espera por HTTP externo expira com 504. Respostas acima de maxResponseBodySize retornam 502 sem repassar conteúdo parcial.
## Aceite
Sem opções, manter o comportamento. Limites de tamanho por endpoint prevalecem por campo. Rejeitar valores inválidos antes de servir. Validar proxy e action direta, preservar cancelamento e idempotência.

## US4 P1 — Regressão de encerramento
Uma conexão de sondagem interrompida durante SIGTERM deve ser repetida até a recusa da porta dentro do prazo original. Continuar exigindo 201 no pedido ativo e saída com sucesso.
