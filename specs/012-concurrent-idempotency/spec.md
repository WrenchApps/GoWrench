# Idempotência simultânea

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Quatro requisições com a mesma chave devem gerar um único pedido no destino. A chave seguinte deve criar outro pedido.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

Executar sobre a conexão inicializada e confirmar status 201 e corpo idêntico para a chave repetida.
