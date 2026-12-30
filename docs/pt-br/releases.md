# Versões e notas de versão

**Documentação da main · latest** · [Imagens Docker](https://hub.docker.com/r/wrenchapps/wrench/tags) · [Releases oficiais](https://github.com/WrenchApps/GoWrench/releases)

Use o seletor **Versão** ao lado do idioma no topo de qualquer guia. Por enquanto, só `latest` está disponível. O menu lista apenas versões com documentação publicada.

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
4. Na publicação, mova as notas para o histórico com data, tag Git, imagem exata, PRs, mudanças incompatíveis e passos de migração. Vincule os guias PT-BR e EN do diretório `docs/` na tag. O portal acompanha a `main`.

## Notas de versão

### latest · Alterações ainda sem versão oficial

- **Documentação** — [Configuração com IA](ai.md) e exemplo Docker sem compilação local.
- **Homologação** — CI e regressão em pushes de RC. Imagens de RC ganham tags próprias.
- **Migração** — Os manifests permanecem compatíveis. Para testar uma RC, troque `latest` pela tag da execução correspondente.

### Histórico oficial

Ainda não há versões oficiais registradas neste histórico.
