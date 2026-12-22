# Cache entre versões

## US1 (P2)

Como mantenedor, quero detectar regressões antes de atualizar instalações existentes.

## Aceitação

Compartilhar Redis entre binários de duas revisões e comparar respostas e chamadas nos dois sentidos. Registrar desvios sem alterar o comportamento de produção.
No CI Linux, compilar as duas revisões sem depender da propriedade do checkout e limpar os binários mesmo após falha de build.
