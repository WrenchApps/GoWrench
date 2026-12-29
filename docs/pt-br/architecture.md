# Da configuração à resposta

Ao iniciar, o GoWrench lê os arquivos selecionados, interpola variáveis de ambiente e combina os blocos. A aplicação prepara conexões, chaves e certificados e monta uma cadeia de handlers por endpoint. Reinicie o processo depois de editar o YAML.

## Uma requisição por dentro

Etapa | O que acontece
---|---
1 · HTTP | Método e rota selecionam a cadeia. O corpo inicial vem do cliente.
2 · Acesso | Autorização, limite de requisições e idempotência são avaliados nessa ordem quando habilitados. Uma resposta em cache pode evitar a operação.
3 · Fluxo | Para cada action, um mapa opcional transforma a entrada, a action executa e outro mapa pode transformar o resultado.
4 · HTTP | O último handler envia status, cabeçalhos e corpo acumulados. O modo streaming tem restrições próprias.

## Onde ficam os dados?

Cada requisição tem seu próprio `WrenchContext` (requisição, endpoint e sinalizadores) e `BodyContext` (corpo atual, resultados preservados, status e cabeçalhos). Não use um resultado preservado para compartilhar estado entre pedidos. Para repetir uma resposta por chave, veja [Redis](connections.md).

Acompanhe o [exemplo de fluxo](flow.md). Inverta as duas actions e observe como a resposta final muda.
