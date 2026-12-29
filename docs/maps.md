# Expressions and maps

Quote YAML expressions. Compare the results for `{"order":{"id":"A1"},"empty":"","flag":false}`.

Expression | Result
---|---
`{{bodyContext.order.id}}` | `A1`
`{{empty}}??guest` | Empty string. Only null or missing values activate the fallback.
`{{empty}}???guest` | `guest`
`{{flag}}???guest` | `false`
`{{wrenchContext.request.headers.X-Order}}` | Client header
`{{wrenchContext.response.httpStatusCode}}` | Current status
`{{bodyContext.actions.lookup.id}}` | Field from the result preserved by `lookup`

`???` runs before `??`. Zero and false are values. To use a different body, set `body.use: "{{bodyContext.actions.lookup}}"` after a `lookup` action with `body.preserveCurrentBody: true`. See the [encoding flow](recipes.md).

## Transform an order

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

`trigger.before` maps the input. Use `trigger.after` to transform output. Here `duplicate` reads the `id` created by `rename`. Spaces around the rename separator are invalid.

## Operation order

Without `sequence`, the order is `rename → new → duplicate → remove → parse → format → math → concatenate`.

Use `new` to create fields, `parse` for conversions, `format.date` for dates and `math` for calculations. When setting `sequence`, include all desired operations in execution order. Maps also process arrays of objects. See precision and time zone examples in the [reference](reference.md).
