# Compatibilidade YAML

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Distinguir o fluxo histórico sem status explícito do fluxo corrigido. Verificar também o status herdado via expressão.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

Em modo estrito, exigir que o exemplo antigo valide e devolva a saudação com status 200 e X-Flow.
