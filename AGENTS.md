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

## Pull requests

Abra os PRs do GoWrench prontos para revisão por padrão. Use rascunho (draft) somente quando o usuário pedir explicitamente.
