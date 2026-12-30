# Plano · 1.2
Base origin/rc/1.2 f212400, destino rc/1.2. Usar o fluxo de transform.yaml e httpRequestMock. Atualizar docs/{,pt-br/}maps.md, examples/expressions.yaml, llms.txt e notas nos dois idiomas. Indexar backlog em specs/README.md.
## Constitution Check
I–IV e VIII preservados com o YAML atual validado. V–VII sem alteração de runtime ou dados reais, com teste HTTP local em tests/integration. Revisão após desenho sem desvios. Sem alteração de schema, menus ou catálogo.
Base sincronizada com b16adda. Auditar configApp*.yaml sem conexões. Incluir docs/examples.md e equivalente PT-BR nos menus e llms.txt. Sincronizar comentários YAML com guias e testar cobertura do índice.

## Implementação CM01–CM08 · 1.2 · rc/1.2 · PR 121
Base c9691ef. Renumerar a spec para 093 pois 092 já identifica gateway-security. Constitution Check I–VIII: YAML operations opcional e exclusivo, sem novas actions ou dependências, estado por requisição. Reutilizar cálculos exatos, expressões, triggers e mapas existentes. Diagnósticos sem payload. Cobrir configuração, rotas e regressões. Atualizar maps.md, examples.md, fields.md, releases.md nos dois idiomas, examples/operations.yaml e llms.txt. Sem alteração de menu ou catálogo de actions.
Revisão após implementação. Validar Contract.Valid no processo antes de montar as rotas. Cobrir o prefixo bodyContext em whenEquals e documentar migração. A sincronização da RC trouxe três exemplos de segurança, agora indexados. Constitution Check final sem dependências adicionais, publicação de saída apenas após o último passo.
