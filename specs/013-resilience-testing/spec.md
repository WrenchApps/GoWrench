# Resiliência HTTP

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Observar a resposta a HTML, corpo vazio, JSON truncado e queda do destino. Uma chamada independente precisa continuar funcionando.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

Uma chamada lenta não deve bloquear outra rota. Com clientes Redis e Kafka fechados, registrar a resposta. Em modo estrito, exigir HTTP 5xx diante de conexão recusada.
