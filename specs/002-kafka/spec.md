# Kafka — caracterização

## Cenário de uso

Como mantenedor do GoWrench, quero detectar mudanças antes de atualizar uma instalação existente.

## Requisitos e aceitação

Publicar um pedido e conferir chave, cabeçalho e corpo recebidos, além do HTTP 200. O resultado deve identificar o cenário e registrar qualquer diferença observada.

## Limites

Usar somente dados de teste. Indisponibilidade de uma dependência deve ser informada separadamente.
Uma execução local não certifica as versões instaladas em clientes.
