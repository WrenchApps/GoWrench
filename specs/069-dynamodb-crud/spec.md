# GW-09 · Operações DynamoDB
## US1 (P1)
Como consumidor quero persistir documentos e paginar consultas usando os comandos já declarados em YAML.
## Aceite
Com tabela orders e partitionKeyName id, create de {"id":"A1"} retorna 201 e repetição 409. Update substitui item existente (200) ou retorna 404. createOrUpdate grava em ambos os casos com 200. List retorna 200 com items e nextKey opcional. Preservar get e delete.
Corpos de escrita ou chaves inválidos retornam 400. Em list o corpo vazio ou {} solicita a primeira página. Enviar nextKey como startKey na próxima chamada. Sem suporte a índices ou alterações parciais.

## Contrato da listagem

```yaml
actions:
  - id: listEvents
    type: dynamodb
    dynamodb:
      tableId: events
      command: list
      key: {partitionKeyValue: A}
```

Com limite de 1, retornar por exemplo `{"items":[{"owner":"A","date":"01"}],"nextKey":{"owner":"A","date":"01"}}`. Não aceitar cursores de outra partição. Uma chave de partição configurada e não resolvida deve resultar em 400. Sem bloco key, a listagem percorre a tabela em páginas. O operador deve revisar as permissões de rotas existentes antes de publicar.
