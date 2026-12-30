# Versões e notas de versão

**Guia de configuração 1.2** · [Teste expressões e mapas localmente](maps.md) com JSON, headers e valores alternativos. Consulte os [exemplos YAML](examples.md) por objetivo e pré-requisito.

## 1.2 em homologação

[Mapas de contrato](maps.md) ganham operações ordenadas opcionais, filtros por status, projeção, conversões e agregações. Antes de atualizar, remova duplicações e omissões de `sequence` e corrija `parse.whenEquals` sem separador. Corpos inválidos ou itens nulos em mapas retornam 500 sem saída parcial. Em `parse.whenEquals`, `"{{bodyContext.status.open:active}}"` agora também troca `open` por `active` no campo `status`. Revise regras com esse prefixo que antes não tinham efeito.

Confira [políticas do gateway](security-gateway.md), [schemas](security-schemas.md), [saída HTTP](security-outbound.md) e [identidade](security-identity.md). Antes da atualização, alinhe o algoritmo JWT ao emissor e revise scopes completos. Tokens antes aceitos por outro algoritmo ou escopo parcial serão recusados. Ao habilitar mTLS, adapte as sondas do Helm, inclusive /hc. Políticas e schemas são opcionais.

**Documentação da main · latest** · [Imagens Docker](https://hub.docker.com/r/wrenchapps/wrench/tags) · [Releases oficiais](https://github.com/WrenchApps/GoWrench/releases)

Use o seletor **Versão** ao lado do idioma no topo de qualquer guia. O menu lista apenas versões com documentação publicada.

## Qual versão estou usando?

Para [testar a primeira API](quick-start.md), use `docker pull wrenchapps/wrench:latest`. A tag `latest` pode mudar. O campo `service.version` do YAML identifica a sua API.

| Referência | Significado |
| --- | --- |
| `1.2` | Major 1, minor 2. Não publicamos patches como 1.2.1. Correções entram na próxima minor. |
| `rc/1.2` | Branch de homologação da linha 1.2. |
| `v1.2` | Exemplo de tag Git imutável para uma versão oficial autorizada. Publica `wrenchapps/wrench:1.2`. |

## Como uma versão chega à produção

1. Crie a RC a partir da `main`, que representa a base estável. Abra PRs de features e correções para a RC da entrega. Inclua testes, guias e notas nos dois idiomas.
2. Para homologar, confira a execução concluída de **Build and Push Docker Image** no commit da RC. Com o workflow atualizado, a execução 123 produz `docker pull wrenchapps/wrench:1.2-rc.123`. Apenas a `main` atualiza `latest` e a tag numérica. Branches antigas podem usar o workflow anterior.
3. Após homologação, promova a RC em um único PR para `main`. Sincronize as RCs posteriores. A publicação oficial requer autorização do mantenedor.
4. O portal reúne as versões publicadas. A raiz acompanha a `main`. Cada RC tem endereço próprio, por exemplo `/GoWrench/versions/1.2-rc/`, e usa a imagem do último build bem-sucedido. A versão oficial fica em `/GoWrench/versions/1.2/`. Ao trocar de versão, o seletor preserva idioma e página quando disponíveis.

## Operação do portal

Depois da primeira promoção da automação para `main`, configure **Settings → Pages → Source → GitHub Actions** e execute **Versioned documentation** na `main`. O workflow recompõe o portal após cada build Docker bem-sucedido ou publicação oficial. Para remover uma RC encerrada do menu, execute-o novamente após excluir a branch. As versões oficiais continuam acessíveis.

Cada build de RC também inclui o artefato `rc-docs-N`. Sirva a pasta extraída por HTTP e abra `versions/1.2-rc/` no exemplo da versão 1.2. Essa prévia funciona antes da primeira promoção.

Cada RC lista os PRs mesclados na sua branch e presentes no commit da imagem. Os títulos permanecem no idioma original. Registre incompatibilidades e migrações nos dois guias antes da promoção. A publicação oficial salva a lista no GitHub Release.

## Aprovação da versão oficial

1. Configure revisores obrigatórios no ambiente `production` e restrinja-o à `main`. Proteja as tags `v*` contra alterações e exclusão. Configure os segredos Docker Hub usados pelo build.
2. Promova a RC por PR. Aguarde CI, Regression e Docker na `main`. O comparador verifica oito respostas HTTP com os exemplos anteriores `hello` e `flow`. Teste separadamente suas integrações e manifests.
3. Em **Actions → Publish approved release → Run workflow**, selecione `main` e confirme a tag `vX.Y`, o número do PR de promoção e o SHA completo da `main`. Aprove o ambiente. O workflow reutiliza a imagem desse commit, publica `X.Y` e cria a tag e o GitHub Release. Não crie a tag manualmente.

## Notas de versão

### latest · Alterações ainda sem versão oficial

Helm · [Teste a rota /hello e instale sua API no Kubernetes](kubernetes.md).

RC 1.2 · [Chart Helm para Kubernetes](kubernetes.md) com duas réplicas, Service privado por padrão e opções de LoadBalancer, Ingress e HPA. Sem migração de manifesto.

- **Documentação** — [Configuração com IA](ai.md) e exemplo Docker sem compilação local.
- **Homologação** — CI e regressão em pushes de RC. Imagens de RC ganham tags próprias.
- **Migração** — Os manifests permanecem compatíveis. Para testar uma RC, troque `latest` pela tag da execução correspondente.

### Histórico oficial

Ainda não há versões oficiais registradas neste histórico.
