# Carga HTTP

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Medir latências P95 e P99, requisições por segundo e erros em cinco perfis, incluindo estabilidade.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

Perfis smoke, load, stress, spike e soak devem completar com pelo menos uma chamada, sem erros HTTP ou respostas fora do contrato.
