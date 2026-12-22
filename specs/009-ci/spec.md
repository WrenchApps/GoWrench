# Regressão contínua — caracterização

## Cenário de uso

Como mantenedor do GoWrench, quero detectar mudanças antes de atualizar uma instalação existente.

## Requisitos e aceitação

Executar os casos locais e os serviços isolados em pull requests sem remover a verificação existente. O resultado deve identificar o cenário e registrar qualquer diferença observada.

## Limites

Usar somente dados de teste. Indisponibilidade de uma dependência deve ser informada separadamente.
Uma execução local não certifica as versões instaladas em clientes.
