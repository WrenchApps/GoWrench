# O que mudou no GoWrench

<!-- version-index -->

Use o seletor **Versão** para consultar a entrega que você usa. O sufixo `-rc` indica uma versão em teste. Confira a tag na imagem Docker da aplicação. O campo `service.version` identifica a sua API.

**Documentação da main · latest** · [Imagens Docker](https://hub.docker.com/r/wrenchapps/wrench/tags) · [Versões oficiais](https://github.com/WrenchApps/GoWrench/releases)

## 1.2 · Novidades

- **Fluxos condicionais.** Escolha a próxima action pelo corpo, cabeçalho ou resultado anterior. [Teste entrega expressa e retirada na loja](flow.md).
- **Composição de respostas.** [Consulte serviços em paralelo](flow.md), [encadeie funções](maps.md) e [valide ou filtre o JSON de saída](security-schemas.md). Os três recursos são opcionais e dispensam migração.
- **Mapas de contrato.** Transforme os itens de um pedido, some preços e escolha os campos de saída com [operações ordenadas](maps.md).
- **Gateway.** Configure [políticas de acesso](security-gateway.md), [validação de JSON](security-schemas.md), [destinos permitidos](security-outbound.md) e [identidade](security-identity.md).

### Melhorias e exemplos

- Abra **Buscar** com `/` ou pelo topo da página, inclusive no celular. Use os atalhos para exemplos, campos, mapas e actions.
- Encontre um [exemplo YAML por objetivo](examples.md). Os 17 arquivos `configApp*.yaml` da raiz mantêm seus caminhos e passam pela validação automática.
- Teste [GoWrench no Kubernetes](kubernetes.md) com a rota `/hello` antes de configurar serviços próprios.

### Correções

Mapas rejeitam sequências repetidas ou incompletas na inicialização. Entradas inválidas e objetos nulos em listas retornam HTTP 500 sem resposta parcial. `parse.whenEquals` reconhece o prefixo `bodyContext`.

### Antes de atualizar

1. Mantenha `actionId` e `flowActionId` nas rotas atuais. Ao adotar `flow`, substitua o campo anterior nessa rota.
2. Liste cada operação uma vez em `sequence`. Corrija `whenEquals` sem `:` e revise regras com `bodyContext` que antes não tinham efeito.
3. Confira o algoritmo JWT e os escopos completos do emissor. Tokens com algoritmo diferente ou escopo parcial serão recusados. Para mTLS, adapte as sondas do Helm, inclusive `/hc`.

## Notas de versão

### latest · Histórico de alterações

Consulte as [publicações no GitHub](https://github.com/WrenchApps/GoWrench/releases) ou escolha uma versão no topo da página.

### Histórico oficial

As versões oficiais aparecem aqui após a publicação.
