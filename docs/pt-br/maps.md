# Expressões e mapas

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
      sequence: [rename, duplicate, remove]
      rename: ["code:id"]
      duplicate: ["id:reference"]
      remove: [internal]
```

`trigger.before` aplica o mapa à entrada. Use `trigger.after` para transformar a saída. Neste exemplo `duplicate` lê o `id` criado por `rename`. Separar origem e destino com espaço invalida o rename.

## Ordem das operações

Sem `sequence`, a ordem é `rename → new → duplicate → remove → parse → format → math → concatenate`.

Use `new` para criar campos, `parse` para conversões, `format.date` para datas e `math` para cálculos. Ao definir `sequence`, inclua todas as operações desejadas na ordem de execução. O mapa também percorre listas de objetos. Veja exemplos de precisão e fuso na [referência](reference.md).
