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
