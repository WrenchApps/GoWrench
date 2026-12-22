# Isolamento concorrente

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Em 64 chamadas sobre a mesma cadeia, cada resposta deve conservar apenas o ID, o valor calculado e o corpo da requisição correspondente.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

Correlacionar cada pedido ao trace remoto e conferir a tag de identificação com 64 IDs sintéticos distintos.
