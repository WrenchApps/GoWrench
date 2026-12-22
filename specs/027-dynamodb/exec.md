# Execução — Operações DynamoDB

Teste em `tests/external/dynamodb_test.go`. Formatação com `gofmt -w`.

`./tests/external/run.ps1 dynamodb` passou com DynamoDB Local.

Com registro pré-carregado, create e update indicam chave ausente, createOrUpdate retorna ValidationException e list indica operação não implementada. Todos retornam 500. A leitura posterior preservou o original. Escritas bem-sucedidas permanecem sem comprovação.
