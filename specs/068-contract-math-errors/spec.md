# GW-08 · Interrupção de mapas após erro
## US1 (P1)
Como consumidor quero receber um erro HTTP previsível quando o mapa não puder calcular um valor.
## Aceite
Em math: ["cost.total*2"] seguido de concatenate, um valor ausente, nulo ou incompatível deve retornar 500 text/plain sem panic nem resultado parcial. Preservar objetos e listas válidos nos dois modos de ordenação.
Não alterar a precisão numérica, a sintaxe dos mapas ou a política de recuperação de outras actions.
