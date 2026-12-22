# Observabilidade

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Medir sucesso e recusa na rota com método e status corretos e rastros finalizados sem o valor da credencial.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

Na recusa 401 não deve haver span da action. No sucesso 200, o span da action deve pertencer ao trace do pedido.
