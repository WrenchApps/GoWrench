# Cobertura de código

## Cenário de uso (P1)

Como mantenedor, quero detectar regressões antes de alterar o comportamento da aplicação.

## Requisitos e critérios de sucesso

Gerar percentual geral e detalhamento por função disponível para revisão em PRs e na main.

## Casos limites e premissas

Usar apenas dados fictícios. Falha de infraestrutura deve ser distinguida de uma resposta
inesperada. Registrar divergências conhecidas sem mudar a aplicação para fazer o teste passar.

## Verificação adicional

O relatório deve separar a cobertura local das integrações que dependem de serviços externos e estar disponível em HTML.
