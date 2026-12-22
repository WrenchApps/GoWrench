# DynamoDB — caracterização

## Cenário de uso

Como mantenedor do GoWrench, quero detectar mudanças antes de atualizar uma instalação existente.

## Requisitos e aceitação

Criar, consultar e excluir um registro. Duplicidade deve retornar 409 e consulta após exclusão deve retornar 404. O resultado deve identificar o cenário e registrar qualquer diferença observada.

## Limites

Usar somente dados de teste. Indisponibilidade de uma dependência deve ser informada separadamente.
Uma execução local não certifica as versões instaladas em clientes.
