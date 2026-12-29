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

## Pull requests

Abra os PRs do GoWrench prontos para revisão por padrão. Use rascunho (draft) somente quando o usuário pedir explicitamente.

Agrupe mudanças relacionadas, testes e documentação em um único PR para `main`.
Não encadeie PRs entre branches de trabalho. Use outro destino ou separe os PRs somente
quando o usuário pedir explicitamente. Confirme o destino e a inclusão de todas as etapas.

Ao concluir uma tarefa com alterações no repositório, faça commit apenas das mudanças da tarefa
e publique a branch. Se já houver um PR aberto para esse trabalho, atualize-o. Caso contrário,
abra um PR para a branch de destino definida acima. Confira se o PR inclui o último commit
e envie o link na resposta final. Não faça merge automático. Respeite pedidos explícitos para
manter as mudanças locais. Se a publicação falhar, informe o bloqueio e o que ficou pendente.
