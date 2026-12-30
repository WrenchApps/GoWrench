# Valide pedidos e respostas JSON

Aceite pedidos com valor de pelo menos 0,01 e um e-mail do cliente. O exemplo simula a resposta para você conferir o resultado localmente sem banco de dados.

## Teste dois pedidos

Salve o conteúdo em `security-schemas.yaml`. A rota seleciona o esquema `order` pelo ID. O objeto `customer` usa o esquema `contact`, que outras rotas também podem referenciar. O limite de tamanho restringe o volume de dados em memória para a validação.

```yaml
service:
  name: orders
  version: "1"
schemas:
  - id: order
    type: object
    required: [amount, customer]
    additionalProperties: false # Only amount and customer / Apenas amount e customer
    properties:
      amount: {type: number, minimum: 0.01}
      customer: {schemaId: contact}
  - id: contact
    type: object
    required: [email]
    properties:
      email: {type: string, format: email}
api:
  endpoints:
    - route: /orders
      method: post
      schemaId: order
      http: {maxRequestBodySize: 64KiB}
      actionId: accepted
actions:
  - id: accepted
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: application/json, body: '{"accepted":true}'}
```

No Bash, defina `IMAGE` com a imagem candidata do GoWrench 1.2 que inclui este recurso. Na mesma pasta, inicie o Docker com contêineres Linux e a porta 9090 livre.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/demo.yaml \
  -v "${PWD}/security-schemas.yaml:/demo.yaml:ro" "${IMAGE:?Set IMAGE first}"
```

Em outro terminal, compare um pedido válido com outro de valor zero.

```bash
curl -i -H 'Content-Type: application/json' http://127.0.0.1:9090/orders \
  -d '{"amount":12,"customer":{"email":"user@example.org"}}'
curl -i -H 'Content-Type: application/json' http://127.0.0.1:9090/orders \
  -d '{"amount":0,"customer":{"email":"user@example.org"}}'
```

A primeira requisição retorna 200 e `{"accepted":true}`. A segunda retorna 400 com `/amount` na lista de erros. Se ambas retornarem sucesso, confira a versão da imagem e o `schemaId` da rota. Pare o contêiner com Ctrl+C.

## Adapte as regras

Sem `schemaId`, a rota mantém o comportamento anterior. Para validar, dê a cada item de `schemas` um `id` de texto único. Use `schemaId` em uma rota ou dentro de um esquema, por exemplo `items: {schemaId: contact}` para uma lista de contatos. Ao iniciar, o gateway resolve referências entre arquivos e rejeita IDs ausentes, ciclos, palavras-chave desconhecidas e referências externas.

As regras seguem este subconjunto do JSON Schema 2020-12. Use `type` para especificar os tipos permitidos. Os campos são opcionais até que você os inclua em `required`. Campos extras são aceitos por padrão. Os formatos declarados são verificados.

- `type` (object, array, string, integer, number, boolean, `"null"`), `title`, `description`, `enum`, `const`
- `properties`, `required`, `additionalProperties`, `minProperties`, `maxProperties`
- `items`, `minItems`, `maxItems`, `uniqueItems`
- `minimum`, `maximum`, `exclusiveMinimum`, `exclusiveMaximum`, `multipleOf`
- `minLength`, `maxLength`, `pattern` (Go), `format` (uuid, email, date, date-time, time, ipv4, ipv6, uri, hostname)
- `allOf`, `anyOf`, `oneOf`, `not`, `schemaId`

Depois da autorização e do limite de requisições, o gateway verifica o corpo JSON antes da idempotência e das actions. Uma resposta 400 inclui até 32 erros com `field` (caminho JSON Pointer, vazio para a raiz) e `message`. Envie um único valor JSON em UTF-8 com chaves únicas por objeto. Os limites são 128 níveis de objetos e listas, 1024 caracteres por número e expoente entre −1024 e 1024. Corpos acima do tamanho configurado retornam 413 antes da validação.

## Controle o que chega ao cliente

Na [oferta](flow.md), remova `projectResponse: true` e mantenha `responseSchemaId: offer`. A resposta inclui `supplier`, proibido por `additionalProperties: false`, e a rota devolve 502. Por padrão, a validação mantém intacto o JSON aprovado. Sem `responseSchemaId`, a resposta segue sem essa verificação.

Ative `projectResponse: true` para remover campos extras antes de validar. Declare tipos explícitos, `properties` nos objetos e `items` nas listas, inclusive nos níveis internos. Pode reutilizar `schemaId`. A filtragem não aceita `anyOf`, `oneOf`, `allOf` ou `not`.

A verificação exige a resposta completa e não aceita `streamResponse: true`. Vale para 2xx, exceto 204 e 205. JSON inválido, chaves duplicadas ou violação do schema retornam HTTP 502 com `{"message":"Response validation failed"}`.
