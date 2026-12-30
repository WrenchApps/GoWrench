# Expressões e mapas

## Monte seu primeiro mapa com expressões

Vamos responder a um POST com o nome de exibição e o canal do cliente. O exemplo usa Docker e curl, sem credenciais ou serviços externos. Salve o conteúdo abaixo como [expressions.yaml](https://wrenchapps.github.io/GoWrench/examples/expressions.yaml).

```yaml
service: {name: profiles, version: "1"}
api:
  endpoints:
    - {route: /profile, method: post, actionId: echo}
actions:
  - id: echo
    type: httpRequestMock
    trigger:
      before: {contractMapId: profile}
    http:
      mock: {mirrorBody: true, statusCode: 200, contentType: application/json}
contract:
  maps:
    - id: profile
      new:
        # ??? skips empty text. / ?? preserva texto vazio na linha raw.
        - "display:{{bodyContext.user.name}}???guest"
        - "raw:{{user.name}}??guest"
        - "channel:{{wrenchContext.request.headers.X-Channel}}???web"
        - "points:{{user.points}}???unknown"
        - "active:{{user.active}}???unknown"
      remove: [user]
```

Em cada linha de `new`, à esquerda do primeiro `:` fica o campo de saída. À direita vem o valor. Em `display`, o mapa lê `user.name` do JSON e usa `guest` se faltar um nome. `raw` mantém o texto vazio. Por padrão, `new` roda antes de `remove`, então o objeto `user` só sai depois da leitura. Outros campos da raiz continuam na resposta.

Na pasta do arquivo, execute em Bash. Reinicie o contêiner depois de editar o YAML.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/expressions.yaml -v "${PWD}/expressions.yaml:/expressions.yaml:ro" wrenchapps/wrench:latest
```

Em outro terminal, envie um nome vazio com o canal `app`.

```bash
curl -i http://127.0.0.1:9090/profile -H 'Content-Type: application/json' -H 'X-Channel: app' -d '{"user":{"name":"","points":0,"active":false}}'
```

Resposta esperada · HTTP 200

```json
{"active":false,"channel":"app","display":"guest","points":0,"raw":""}
```

Agora omita o header e os campos de `user`. Repita com `{"user":{"name":null}}` para obter a mesma resposta.

```bash
curl -i http://127.0.0.1:9090/profile -H 'Content-Type: application/json' -d '{"user":{}}'
```

Resposta esperada · HTTP 200

```json
{"active":"unknown","channel":"web","display":"guest","points":"unknown","raw":"guest"}
```

Observe os tipos. O valor literal `unknown` é texto. Se o consumidor sempre espera número ou booleano, evite esse padrão para `points` e `active`.

## De onde vem o valor?

Na carga, `{{SERVICE_NAME}}` é substituído se existir uma variável de ambiente com esse nome. A substituição acontece antes da leitura do YAML. Evite colisões com os nomes das expressões. Durante a requisição, use expressões somente em campos que as aceitam, como os valores de `new`. Use o valor inteiro entre aspas no YAML e mantenha o caminho sem espaços dentro das chaves.

Origem | Expressão | Exemplo ou requisito
---|---|---
JSON | `{{user.name}}` | Atalho de `{{bodyContext.user.name}}`
Rota | `{{wrenchContext.request.uri.params.id}}` | `/orders/{id}/items` → `/orders/42/items` → `"42"`
URI | `{{wrenchContext.request.uri}}` | `/orders/42/items?limit=3`
Header | `{{wrenchContext.request.headers.X-Channel}}` | Ausente retorna texto vazio. Use `???web`.
Status | `{{wrenchContext.response.httpStatusCode}}` | Texto, por exemplo `"203"`
Resultado anterior | `{{bodyContext.actions.lookup.id}}` | Exige que `lookup` tenha preservado o resultado
UUID | `{{uuid}}` | Gerado a cada avaliação
Data | `{{time 2006-01-02}}` | Data local do processo no formato ano-mês-dia

## Como escolher um valor alternativo

Leia as opções da esquerda para a direita. `{{nickname}}???{{user.name}}???guest` tenta apelido, nome e por fim o texto `guest`. Use `??` se quiser manter texto vazio. `???` também descarta `""`, mas aceita espaços, zero e `false`. Termine com um valor explícito e evite misturar operadores na mesma cadeia.


Use aspas nas expressões YAML. Para o corpo `{"order":{"id":"A1"},"empty":"","flag":false}`, compare os resultados.

Expressão | Resultado
---|---
`{{bodyContext.order.id}}` | `A1`
`{{empty}}??guest` | Texto vazio. Só null ou ausência ativa a alternativa.
`{{empty}}???guest` | `guest`
`{{flag}}???guest` | `false`
`{{wrenchContext.request.headers.X-Order}}` | Cabeçalho do cliente
`{{wrenchContext.response.httpStatusCode}}` | Status atual
`{{bodyContext.actions.lookup.id}}` | Campo do resultado preservado por `lookup`

`???` é avaliado antes de `??`. Zero e false são valores. Para usar outro corpo, declare `body.use: "{{bodyContext.actions.lookup}}"` depois de uma action `lookup` com `body.preserveCurrentBody: true`. Confira o [fluxo de codificação](recipes.md).

## Transformar um pedido

```yaml
service: {name: orders, version: "1"}
api:
  endpoints:
    - {route: /orders, method: post, actionId: normalize}
actions:
  - id: normalize
    type: httpRequestMock
    trigger:
      before: {contractMapId: public}
    http:
      mock: {mirrorBody: true, contentType: application/json}
contract:
  maps:
    - id: public
      # Copy id before cleanup. / O duplicate usa o id criado pelo rename.
      sequence: [rename, duplicate, remove]
      rename: ["code:id"]
      duplicate: ["id:reference"]
      remove: [internal]
```

`trigger.before` aplica o mapa à entrada. Use `trigger.after` para transformar a saída. Neste exemplo `duplicate` lê o `id` criado por `rename`. Separar origem e destino com espaço invalida o rename.

## Ordem das operações

Sem `sequence`, a ordem é `rename → new → duplicate → remove → parse → format → math → concatenate`.

Use `new` para criar campos, `parse` para conversões, `format.date` para datas e `math` para cálculos. Ao definir `sequence`, inclua todas as operações desejadas na ordem de execução. O mapa também percorre listas de objetos. Veja exemplos de precisão e fuso na [referência](reference.md).

**Por que `copy` ficou `null`?** Se a entrada só tem `old`, após `rename: ["old:id"]` a expressão `new: ["copy:{{id}}"]` ainda consulta o corpo de entrada do mapa. Use `duplicate: ["id:copy"]` para copiar o valor já renomeado. Em listas, as operações percorrem objetos, mas a expressão continua consultando o corpo inteiro. Evite itens `null` e inclua cada operação configurada uma única vez em `sequence`, especialmente `remove`.

## Resuma um pedido com operações em ordem

Quer devolver só o código do pedido, o total, a média e a quantidade de itens? Salve o arquivo abaixo como [operations.yaml](https://wrenchapps.github.io/GoWrench/examples/operations.yaml).

```yaml
service: {name: orders, version: "1"}
api:
  endpoints:
    - {route: /summary, method: post, actionId: echo}
actions:
  - id: echo
    type: httpRequestMock
    http:
      mock: {mirrorBody: true, statusCode: 200, contentType: application/json}
    trigger:
      after: {contractMapId: summary}
contract:
  maps:
    - id: summary
      operations:
        - {op: rename, field: code, to: id}
        - {op: trim, field: id}
        - {op: uppercase, field: id}
        - {op: new, field: reference, value: "{{current.id}}", whenStatus: 200}
        # One price per item. / Converta cada preço antes de somar.
        - {op: convert, each: items, field: price, value: decimal}
        - {op: sum, field: items, key: price, to: total}
        - {op: avg, field: items, key: price, to: average}
        - {op: count, field: items, to: count}
        # Expose only these fields. / Retorne apenas estes campos.
        - {op: select, fields: [reference, total, average, count]}
```

Na pasta do arquivo, inicie o GoWrench com Docker em Bash. Pare o exemplo anterior com Ctrl+C para liberar a porta. O exemplo exige a versão 1.2 com `operations`. Enquanto estiver em homologação, troque `latest` pela tag da RC que contém esta mudança.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/operations.yaml -v "${PWD}/operations.yaml:/operations.yaml:ro" wrenchapps/wrench:latest
```

Em outro terminal, envie dois preços como texto e um campo extra.

```bash
curl -i http://localhost:9090/summary -H 'Content-Type: application/json' -d '{"code":" a1 ","items":[{"price":"0.10"},{"price":"0.20"}],"private":1}'
```

HTTP 200

```json
{"average":0.15,"count":2,"reference":"A1","total":0.3}
```

O mapa lê `code`, muda o nome para `id`, tira os espaços e passa o texto para maiúsculas. A etapa `new` copia o resultado para `reference` se a resposta for 200. O `each` converte os preços de cada item. Por último, `select` deixa passar apenas os quatro campos da resposta.

### Qual valor a expressão lê?

Em `new` e `concatenate`, use estes caminhos com `operations`. Se a entrada for uma lista de pedidos, cada pedido começa com seu próprio contexto.

Expressão | No exemplo
---|---
`{{input.code}}` | Valor original `" a1 "`
`{{current.id}}` | Resultado das etapas anteriores `"A1"`
`{{item.price}}` | Com `each: items`, preço do item atual. Sem `each`, `item` e `current` são o mesmo objeto.
`{{bodyContext.code}}` | Consulta o corpo inteiro na entrada do mapa, como nos mapas antigos.

Para aceitar um nome ausente, use `value: "{{item.name}}???guest"` em `new`. Sem alternativa, uma referência ausente pode criar um campo `null`.

### Como adaptar as etapas

Cada linha começa com `op`. As etapas podem se repetir e seguem a ordem escrita. `field` indica o caminho, por exemplo `customer.name`. O destino `to` pode criar objetos intermediários. Use pontos entre nomes, sem índices ou espaços.

Operação | Como usar
---|---
`rename`, `duplicate` | Mova ou copie `field` para `to`.
`new`, `concatenate` | Atribua `value` a `field` ou acrescente o valor ao texto existente.
`select`, `remove` | Mantenha ou exclua os nomes diretos de `fields: [id, name]`. Selecionar um objeto inclui todos os seus filhos.
`trim`, `uppercase`, `lowercase` | Remova espaços nas pontas ou altere a caixa do texto em `field`.
`replace` | Troque todas as ocorrências literais de `find` em `field` por `value`. Use `value: ""` para apagar.
`convert` | Converta `field` com `value` igual a `string`, `integer` (64 bits com sinal), `decimal` ou `boolean` (`true` ou `false`).
`math`, `format` | Para `field`, use `value: "*2"` para dobrar um número ou `value: "dd/MM/yyyy"` para formatar uma data.
`sum`, `avg`, `count` | Leia a lista `field` e grave em `to`. Para somar ou calcular a média de objetos, indique `key`. Omita `key` em listas numéricas. `count` conta todos os itens.

Qualquer passo aceita `each` para percorrer uma lista de objetos, inclusive `order.items`, e `whenStatus` para executar só com o status HTTP atual indicado (100 a 599). Sem essas opções, o passo atua na raiz de cada objeto e não filtra por status. Prefira `trigger.after` para consultar o status da resposta.

Experimente `{"code":"a","items":[]}` no corpo JSON. A soma e a contagem retornam zero e a média retorna `null`. Médias com expansão infinita são arredondadas para 16 casas decimais.

### Erros e migração para 1.2

Troque um preço por `"abc"`. A resposta será HTTP 500 com `Failed to apply contract map.`. O mesmo ocorre com um item nulo onde se espera um objeto, tipo incompatível ou campo obrigatório ausente. Nenhuma parte da lista transformada é devolvida. Confira no log o ID do mapa, a etapa, o campo e os índices a partir de zero.

Pode manter o formato anterior. Se usar `sequence`, enumere cada operação configurada uma vez. Listas vazias, repetições, omissões e operações sem configuração impedem a inicialização. Em `parse.whenEquals`, use `"{{status.open:active}}"`. Para migrar, substitua os blocos antigos e `sequence` por uma lista não vazia de `operations` no mesmo mapa. Misturar os dois formatos é inválido. Em `parse.whenEquals`, `"{{bodyContext.status.open:active}}"` agora também troca `open` por `active` no campo `status`. Revise regras com esse prefixo que antes não tinham efeito.

## Limpe e converta um valor

No [exemplo de estoque](flow.md), `{{bodyContext.actions.product.name | trim | uppercase}}` transforma `"  Café  "` em `"CAFÉ"`. Cada função recebe o resultado da anterior. Use também `lowercase`, `base64`, `base64url` (sem preenchimento) ou `urlquery` em texto. `length` conta caracteres Unicode, itens ou chaves.

Converta valores simples com `string`, `integer`, `decimal` ou `boolean`. Se faltar o valor ou a conversão falhar, use as alternativas `??` ou `???` fora das chaves, como `{{bodyContext.name | trim}}???visitante`. Em `if`, `switch` e `funcGeneral`, use apenas uma expressão, sem alternativas.
