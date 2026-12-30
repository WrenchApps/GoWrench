# Expressions and maps

## Build your first map with expressions

Return a display name and client channel from a POST. You need Docker and curl. No credentials or external services are required. Save the following as [expressions.yaml](https://wrenchapps.github.io/GoWrench/examples/expressions.yaml).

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

Each `new` entry puts the output field to the left of the first `:` and the value to its right. `display` reads `user.name` from JSON and uses `guest` when no name is available. `raw` keeps an empty string. By default, `new` runs before `remove`, so the map reads `user` before dropping it. Other root fields remain in the response.

Run this in Bash from the file’s directory. Restart the container after editing the YAML.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/expressions.yaml -v "${PWD}/expressions.yaml:/expressions.yaml:ro" wrenchapps/wrench:latest
```

In a second terminal, send an empty name with the channel set to `app`.

```bash
curl -i http://127.0.0.1:9090/profile -H 'Content-Type: application/json' -H 'X-Channel: app' -d '{"user":{"name":"","points":0,"active":false}}'
```

Expected response · HTTP 200

```json
{"active":false,"channel":"app","display":"guest","points":0,"raw":""}
```

Now omit the header and the fields inside `user`. Repeat with `{"user":{"name":null}}` for the same result.

```bash
curl -i http://127.0.0.1:9090/profile -H 'Content-Type: application/json' -d '{"user":{}}'
```

Expected response · HTTP 200

```json
{"active":"unknown","channel":"web","display":"guest","points":"unknown","raw":"guest"}
```

Watch the types. The literal `unknown` is text. Avoid that fallback for `points` and `active` if the consumer always expects a number or a boolean.

## Where does the value come from?

At startup, an existing environment variable named `SERVICE_NAME` replaces `{{SERVICE_NAME}}` before YAML parsing. Avoid name collisions with request expressions. During a request, use expressions in fields that support them, such as `new` values. Quote the entire YAML string and keep paths free of spaces inside the braces.

Source | Expression | Example or requirement
---|---|---
JSON | `{{user.name}}` | Short for `{{bodyContext.user.name}}`
Route | `{{wrenchContext.request.uri.params.id}}` | `/orders/{id}/items` → `/orders/42/items` → `"42"`
URI | `{{wrenchContext.request.uri}}` | `/orders/42/items?limit=3`
Header | `{{wrenchContext.request.headers.X-Channel}}` | Missing headers return an empty string. Use `???web`.
Status | `{{wrenchContext.response.httpStatusCode}}` | Text, for example `"203"`
Previous result | `{{bodyContext.actions.lookup.id}}` | Requires a preserved result from `lookup`
UUID | `{{uuid}}` | Generated on each evaluation
Date | `{{time 2006-01-02}}` | Process-local date in year-month-day format

## Choosing a fallback

Read alternatives left to right. `{{nickname}}???{{user.name}}???guest` tries the nickname, then the name, then the literal `guest`. Use `??` to keep empty strings. `???` also skips `""` but accepts whitespace, zero and `false`. End with an explicit value and avoid mixing operators in one chain.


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
      # Copy id before cleanup. / O duplicate usa o id criado pelo rename.
      sequence: [rename, duplicate, remove]
      rename: ["code:id"]
      duplicate: ["id:reference"]
      remove: [internal]
```

`trigger.before` maps the input. Use `trigger.after` to transform output. Here `duplicate` reads the `id` created by `rename`. Spaces around the rename separator are invalid.

## Operation order

Without `sequence`, the order is `rename → new → duplicate → remove → parse → format → math → concatenate`.

Use `new` to create fields, `parse` for conversions, `format.date` for dates and `math` for calculations. When setting `sequence`, include all desired operations in execution order. Maps also process arrays of objects. See precision and time zone examples in the [reference](reference.md).

**Why is `copy` null?** If the input only contains `old`, after `rename: ["old:id"]` the expression in `new: ["copy:{{id}}"]` still reads the map input. Use `duplicate: ["id:copy"]` to copy the renamed value. For arrays, operations visit each object while expressions still read the whole body. Avoid `null` items and list each configured operation exactly once in `sequence`, especially `remove`.

## Summarize an order with ordered operations

Want to return just the order reference, total, average and item count? Save this file as [operations.yaml](https://wrenchapps.github.io/GoWrench/examples/operations.yaml).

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

From the file directory, start GoWrench with Docker in Bash. Stop the previous example with Ctrl+C to free the port. This example requires 1.2 with `operations`. During testing, replace `latest` with the RC tag containing this change.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/operations.yaml -v "${PWD}/operations.yaml:/operations.yaml:ro" wrenchapps/wrench:latest
```

In another terminal, send two prices as strings and one extra field.

```bash
curl -i http://localhost:9090/summary -H 'Content-Type: application/json' -d '{"code":" a1 ","items":[{"price":"0.10"},{"price":"0.20"}],"private":1}'
```

HTTP 200

```json
{"average":0.15,"count":2,"reference":"A1","total":0.3}
```

The map renames `code` to `id`, trims whitespace and converts the text to uppercase. `new` copies the result to `reference` on a 200 response. `each` converts the price on every item. Finally, `select` keeps just the four response fields.

### Which value does an expression read?

Use these paths in `new` and `concatenate` with `operations`. For a list of orders, each order has its own context.

Expression | In this example
---|---
`{{input.code}}` | Original value `" a1 "`
`{{current.id}}` | Result of previous steps `"A1"`
`{{item.price}}` | With `each: items`, the current item’s price. Without `each`, `item` and `current` refer to the same object.
`{{bodyContext.code}}` | Reads the entire input body as in legacy maps.

For a missing name, try `value: "{{item.name}}???guest"` in `new`. Without a fallback, a missing reference can create a null field.

### Customize the steps

Start each entry with `op`. Steps run in the order written and can repeat. `field` names a path such as `customer.name`. The `to` destination can create intermediate objects. Separate names with dots, without indexes or spaces.

Operation | Usage
---|---
`rename`, `duplicate` | Move or copy `field` to `to`.
`new`, `concatenate` | Set `field` to `value` or append the value to existing text.
`select`, `remove` | Keep or drop direct names in `fields: [id, name]`. Selecting an object includes all its children.
`trim`, `uppercase`, `lowercase` | Trim outer whitespace or change the case of text in `field`.
`replace` | Replace all literal occurrences of `find` in `field` with `value`. Use `value: ""` to delete matches.
`convert` | Convert `field` using `value` of `string`, `integer` (signed 64-bit), `decimal` or `boolean` (`true` or `false`).
`math`, `format` | For a given `field`, use `value: "*2"` to double a number or `value: "dd/MM/yyyy"` to format a date.
`sum`, `avg`, `count` | Read the array in `field` and write to `to`. For sums and averages of objects, set `key`. Omit it for numeric arrays. `count` counts every entry.

Every step accepts `each` to traverse an array of objects such as `order.items`, and `whenStatus` to require an exact current HTTP status (100–599). By default the step acts on each root object without filtering by status. Use `trigger.after` to check a response status.

Try an empty `items` array. Sum and count return zero and average returns `null`. Non-terminating averages round to 16 decimal places.

### Errors and migration to 1.2

Change a price to `"abc"`. Expect HTTP 500 with `Failed to apply contract map.`. A null item where an object is required, incompatible type or missing required field also fails. No partially transformed list is returned. Check the log for the map ID, step, field and zero-based indexes.

You can keep the legacy format. If using `sequence`, list each configured operation once. Empty sequences, repeated, missing or unconfigured steps prevent startup. For `parse.whenEquals`, use `"{{status.open:active}}"`. To migrate, replace legacy blocks and `sequence` with a non-empty `operations` list in that map. Mixing both formats is invalid. In `parse.whenEquals`, `"{{bodyContext.status.open:active}}"` now also changes `status` from `open` to `active`. Check previously inactive rules using this prefix.

## Clean and convert a value

In the [stock example](flow.md), `{{bodyContext.actions.product.name | trim | uppercase}}` turns `"  Café  "` into `"CAFÉ"`. Each function receives the previous result. Text also accepts `lowercase`, `base64`, `base64url` (unpadded) and `urlquery`. Use `length` to count Unicode code points, items or keys.

Convert scalars with `string`, `integer`, `decimal` or `boolean`. For missing values or failed conversions, put `??` or `???` outside the braces, e.g. `{{bodyContext.name | trim}}???guest`. In `if`, `switch` and `funcGeneral`, use one expression without alternatives.
