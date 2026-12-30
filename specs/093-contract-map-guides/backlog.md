# Contract Maps · 1.2

CM01–CM08 implementadas em conjunto no PR 121 para rc/1.2. Revisão dos 17 exemplos da raiz em [094](../094-conditional-flows/spec.md).

## 1 · Confiabilidade
- [x] CM01 Validar sequence na carga. Rejeitar repetição, omissão, operação vazia ou sem configuração, inclusive duplicate. Testar rename repetido com remove omitido e garantir que o campo privado desapareça na sequência válida.
- [x] CM02 Validar parse.whenEquals sem separador. Tratar itens null, campos ausentes, tipos inválidos e erros no meio de listas sem panic ou saída parcial. Definir status e mensagens com ID, operação, campo e índice, sem valores sensíveis.
- [x] CM03 Unificar execução padrão e explícita após caracterizar as oito operações. Comparar objeto e lista, before e after, preservação do corpo, erros e chamadas externas.

## 2 · Composição
- [x] CM04 Distinguir entrada, resultado intermediário e item da lista. Cobrir rename seguido de new e comparar com duplicate. Preservar a leitura atual dos manifests existentes.
- [x] CM05 Avaliar condicionais por status e projeção por lista de campos permitidos. Testar campos inesperados.
- [x] CM06 Avaliar trim, maiúsculas, minúsculas, substituição e conversões para texto, inteiro, decimal e booleano. Cobrir Unicode, precisão, vazio, false e zero.
- [x] CM07 Mapear listas aninhadas e agregar soma, média e contagem. Definir resultados para lista vazia e itens inválidos.

## 3 · Sintaxe opcional
- [x] CM08 Prototipar operações ordenadas com parâmetros estruturados e repetição explícita. Comparar com sequence em exemplos equivalentes, definir incompatibilidades e validar manifests legados antes de propor YAML público.

Consulte [os testes e limitações](exec.md) e [o tutorial](../../docs/pt-br/maps.md).

## Exemplos YAML · próxima rodada de documentação
- [x] EX01 Revisar os 17 configApp*.yaml da raiz. Verificar consumidores antes de mover arquivos. Migrar chaves desconhecidas, corrigir as quatro falhas adicionais descritas em exec.md e testar a leitura estrita em CI.
- [ ] EX02 Agrupar por objetivo e escolher um exemplo canônico por caso. Priorizar mapas, cálculos e parâmetros de rota. Vincular os equivalentes antigos ao catálogo e manter os caminhos usados pelos testes.
- [ ] EX03 Comentar os 12 modelos com dependências. Explicar variáveis, campos a trocar e efeitos externos. Incluir comando mínimo, resposta e falha comum nos dois idiomas. Testar com dependências descartáveis antes de marcar como executável.
