# TLS e assinatura — caracterização

## Cenário de uso

Como mantenedor do GoWrench, quero detectar mudanças antes de atualizar uma instalação existente.

## Requisitos e aceitação

Carregar certificado de teste com sua chave, estabelecer TLS e confirmar que a assinatura corresponde ao corpo original. O resultado deve identificar o cenário e registrar qualquer diferença observada.

## Limites

Usar somente dados de teste. Indisponibilidade de uma dependência deve ser informada separadamente.
Uma execução local não certifica as versões instaladas em clientes.
