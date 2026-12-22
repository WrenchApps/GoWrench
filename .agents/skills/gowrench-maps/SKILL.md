---
name: gowrench-maps
description: Criar ou alterar mapas de contrato, triggers before/after, cálculos, conversões e expressões de fallback do GoWrench.
---

# Mapas e expressões do GoWrench

Compare `configAppFlowContractMap.yaml` para encadeamento e `configAppMath.yaml` para cálculos. Rastreie o ID do mapa desde o trigger em `app/handlers/http_chain.go`. O mapa usa o corpo corrente, antes ou depois da action. Confira se o resultado foi preservado em separado pela action.

## Ordem das operações

Em `app/handlers/http_contract_map_handler.go`, `doDefault` aplica rename, new, duplicate, remove, parse, format, math e concatenate nessa ordem. Com `sequence`, `doSequency` executa a lista explícita. Inclua cada operação configurada uma vez. Ao adicionar operação, mantenha os dois caminhos alinhados com `funcValids`, a contagem e as regras em `app/manifest/contract_settings/maps/contract_map_settings.go`.

Teste objeto e lista de objetos, incluindo uma etapa que consome o resultado de outra. Verifique erros de conversão e cálculo, inclusive no meio de uma lista, e o status HTTP final.

## Expressões

Distinga `EnvInterpolation` na carga de `GetCalculatedValue` em `app/contexts/command_context.go` durante a requisição. O avaliador tenta `???` antes de `??`. O primeiro procura valor não nulo cuja representação textual não seja vazia. O segundo aceita texto vazio e descarta apenas nil. Cada alternativa é avaliada recursivamente. Verifique o tipo retornado, inclusive para zero e false.

Cubra ausência, texto vazio, todas as alternativas esgotadas e operadores misturados. Quando nenhum candidato de `???` serve, o código ainda pode entrar no ramo de `??`. Confira o resultado efetivo antes de documentar esse caso.
