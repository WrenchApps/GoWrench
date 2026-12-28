# GW-09 · Operações DynamoDB
Usar o corpo da action, decodificar JSON com números exatos e gravar com PutItem condicional. Listar uma página por chamada (1–100), com Query quando houver chave de partição e Scan caso contrário. Exercitar chaves compostas e verificar persistência no DynamoDB Local.
## Constitution Check
I–IV manter opções existentes e ordem das actions. V–VI isolar estado e credenciais. VII–VIII verificar contrato compartilhado e regressão Go. Após desenho, reutilizar expressões e configuração existentes. Sem alterações em regras de negócio.

## Decisões de compatibilidade

A leitura seguida de escrita podia criar duas respostas de sucesso concorrentes. Usar a condição de existência no PutItem. Manter a substituição integral já prevista pelo handler. Get usa leitura consistente. Delete retorna o valor anterior internamente para distinguir 404 sem consulta separada. Respostas de erro não incluem detalhes de infraestrutura.

A listagem não tinha resposta de sucesso anterior. Adotar uma página por requisição com no máximo 100 itens e chave de continuação, sem varrer a tabela inteira em memória. Uma partição configurada seleciona Query. Sem partição, Scan exige revisão das permissões. Não inferir identidades ou regras de negócio.
