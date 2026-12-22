# Entradas inesperadas

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Variar corpos e campos de manifesto sem pânico. Preservar bytes e confirmar a seleção do resultado anterior.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

Corpos podem conter bytes arbitrários. Para o manifesto, variar texto UTF-8 em body e statusCode e verificar a regra de presença do status.
