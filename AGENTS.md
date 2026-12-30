# GoWrench

O produto permite compor APIs e serviços por YAML. Antes de criar uma nova opção, confira se as actions, expressões e contratos existentes já resolvem o pedido. Preserve o comportamento dos manifests atuais quando a nova opção estiver ausente, salvo mudança explícita de contrato.

Leia os arquivos relevantes em `.agents/skills/` antes de editar. Combine as orientações quando a tarefa atravessar camadas.

- [Manifestos](.agents/skills/gowrench-manifest/SKILL.md) para YAML, carga, merge, validações e referências entre IDs.
- [Actions](.agents/skills/gowrench-actions/SKILL.md) para tipos de ação, integrações, assinatura, DynamoDB e passagem de dados.
- [Mapas](.agents/skills/gowrench-maps/SKILL.md) para mapas de contrato, ordem de operações, expressões e valores alternativos.
- [HTTP](.agents/skills/gowrench-http/SKILL.md) para rotas, cadeia de handlers, autenticação, cache, respostas e telemetria.
- [Testes](.agents/skills/gowrench-testing/SKILL.md) para caracterização, regressão e comparação de comportamento entre versões.

Use o código do módulo `wrench` e o exemplo `configApp*.yaml` mais próximo como referência. Mantenha identificadores e mensagens de validação em inglês. Use valores fictícios em exemplos e testes, sem copiar credenciais dos arquivos de ambiente.

Para alterações Go, formate os arquivos tocados com `gofmt` e rode `go test -v ./...` na raiz, como em `.github/workflows/ci.yaml`. Confira quais testes realmente executaram. O arquivo histórico `app/manifest/load_yaml_file_test.go` contém testes comentados. Para mudanças de comportamento, cubra o caso alterado com teste executável e verifique a compatibilidade do fluxo anterior.

## Fluxo obrigatório do Spec Kit

Para toda mudança no GoWrench, inclusive testes, documentação e CI, siga o Spec Kit.
Antes de editar, leia a Constitution e identifique a especificação em `specs/` ou crie uma
com `$speckit-specify`. Resolva ambiguidades relevantes com `$speckit-clarify` quando necessário.
Registre o plano com `$speckit-plan`, gere as tarefas com `$speckit-tasks` e execute com
`$speckit-implement`. Mantenha `spec.md`, `plan.md` e `tasks.md` sincronizados. Registre em
`exec.md` os comandos, resultados, limitações e pendências. Em caracterização, registre
as falhas encontradas e reserve correções de comportamento para uma mudança própria.

## Documentação para pessoas

Escreva primeiro para quem vai usar o GoWrench, inclusive quem acabou de chegar.
Use a linguagem de quem quer resolver uma tarefa. Evite abrir o guia com uma lista de campos ou com instruções para uma IA.

- Comece pelo resultado que a pessoa vai obter. Mostre o caminho mais curto com
  um exemplo que ela possa copiar, executar e conferir.
- Antes de cada etapa, explique para que ela serve. Apresente termos e siglas
  quando aparecerem pela primeira vez. Diga o que é obrigatório, o que é opcional
  e o que existe só para simular o ambiente do exemplo.
- Divida scripts longos em etapas. Indique onde executar, o que substituir,
  quando abrir outro terminal, qual saída esperar e como investigar uma falha comum.
  Se o exemplo criar recursos, explique como remover apenas os recursos do teste.
- Comente no YAML as escolhas que afetam o resultado. Separe instruções de uso
  das rotinas de publicação e administração destinadas a mantenedores.
- Revise o guia em PT-BR e EN seguindo os passos como uma pessoa sem acesso ao
  código interno. Ela consegue explicar o resultado e adaptar o exemplo à própria API?

## Manutenção do índice técnico

O documento principal é o guia para pessoas. Atualize `docs/llms.txt` a partir dele.
O índice é auxiliar. Ele não determina a linguagem, a estrutura, a navegação ou
a ordem dos exemplos no portal.

- Para cada mudança de uso, atualize no mesmo PR os guias PT-BR e EN, o índice
  `docs/llms.txt` e os exemplos afetados. Use URLs diretas de Markdown e YAML.
- Explique pré-requisitos, campos aceitos, valores padrão, incompatibilidades,
  entrada e saída esperadas e como testar. Separe exemplos locais de integrações
  externas. Use dados fictícios e nomes de variáveis em vez de segredos.
- Ao orientar um consumidor, confira a versão e parta do manifesto validado mais
  próximo. Identifique o que foi testado e qualquer lacuna na documentação.
  Não invente campos para preencher lacunas. Execute `TestDocsAIIndex` com os demais
  testes de documentação.

## Documentação no mesmo PR

Toda funcionalidade, correção ou ajuste que mude como alguém configura, usa ou opera
o GoWrench deve incluir a documentação correspondente **no mesmo PR da mudança**.
Isso inclui alterações de comportamento, valores padrão, validações, erros e migrações.

- No plano, identifique as páginas e os exemplos afetados. Inclua a atualização nas tarefas.
- Atualize o portal em inglês (`docs/`) e português (`docs/pt-br/`). Revise os exemplos
  em `docs/examples/`, o catálogo de actions, o índice de campos e os menus quando afetados.
- Antes de concluir, execute `go test -count=1 -v ./tests/integration -run '^TestDocs'`
  e confira se o PR inclui as páginas e os exemplos atualizados. O Spec Kit e a descrição
  do PR não substituem a documentação publicada.
- Se a mudança for interna e não afetar o uso do produto, registre isso no PR.
  Nesse caso, não é necessário editar o portal.

## Entregas por versão

- `main` representa a última versão estável oficial. Reserve-a para promoções de versão
  e correções urgentes da linha estável.
- Cada versão em desenvolvimento e homologação tem sua própria `rc/x.y`, criada a
  partir da base estável. Registre a versão e o destino no plano antes de iniciar.
  Se a versão não estiver definida e houver dúvida, confirme com o mantenedor.
- Crie `feature/*` e `fix/*` a partir da RC escolhida. Direcione o PR à mesma RC.
  Exemplo — `feature/azure-storage` para `rc/1.2` fica fora da entrega de `rc/1.1`.
- Após homologação, abra um único PR de `rc/x.y` para `main` com a entrega completa.
  Depois da promoção, sincronize a nova base estável com as RCs posteriores.
- Use apenas major.minor, sem releases de patch. Para urgências, prepare a próxima
  minor a partir da estável e propague a correção às RCs aplicáveis.
- Cada RC mantém suas próprias notas PT-BR e EN. Use títulos de PR descritivos. Registre migrações e incompatibilidades nos guias da RC no mesmo PR. O Pages agrega apenas PRs incorporados à revisão publicada.
- Mantenha as notas em `docs/releases.md` e `docs/pt-br/releases.md`. Ao versionar os guias, substitua `latest` pela tag Docker da versão documentada nos exemplos e no `llms.txt`. Na promoção,
  registre data, tag, imagem e links para a documentação da versão.
- Publique uma versão oficial somente com autorização explícita do mantenedor.
  A tag Git `vX.Y` identifica o commit publicado e deve permanecer imutável.
  Cada versão oficial deve ter imagem Docker, changelog e documentação PT-BR e EN
  correspondentes. Imagens de homologação devem ficar separadas de `latest`.

Em branches com o workflow atualizado, pushes para `rc/*` publicam somente
`wrenchapps/wrench:X.Y-rc.N` para `rc/X.Y`, com N igual ao número da execução.
A `main` mantém `latest` nos exemplos e na imagem, além da tag numérica. O fluxo `Publish approved release` promove a imagem testada para `X.Y` e cria a tag `vX.Y`. Não publique tags manualmente.
Antes de criar uma RC, confira o workflow da base. Versões anteriores ainda publicam
`latest` em pushes de RC.

## Pull requests

Abra os PRs do GoWrench prontos para revisão por padrão. Use rascunho (draft) somente quando o usuário pedir explicitamente.

Agrupe mudanças relacionadas, testes, documentação e notas de versão aplicáveis
em um único PR para a RC correspondente. Não encadeie PRs entre branches de features.
Confirme a versão, o destino e a inclusão de todas as etapas. Respeite instruções
explícitas do usuário sobre agrupamento ou destino.

Ao concluir uma tarefa com alterações no repositório, faça commit apenas das mudanças da tarefa
e publique a branch. Se já houver um PR aberto para esse trabalho, atualize-o. Caso contrário,
abra um PR para a branch de destino definida acima. Confira se o PR inclui o último commit
e envie o link na resposta final. Não faça merge automático. Respeite pedidos explícitos para
manter as mudanças locais. Se a publicação falhar, informe o bloqueio e o que ficou pendente.
