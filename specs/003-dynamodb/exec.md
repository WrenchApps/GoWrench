# Execução — DynamoDB

[Especificação](spec.md) · [Plano](plan.md) · [Implementação](../../tests/external/dynamodb_test.go)

```powershell
./tests/external/run.ps1 dynamodb
```

Parcial. O cenário esperado de criação falhou no DynamoDB Local 2.5.4. POST /create com `{"id":"A1","state":"new"}` retornou 500 e `the partition key id not exist in item` em vez de 201. A segunda criação com expectativa 409 ficou bloqueada.

Em `app/handlers/dynamodb_handler.go`, o caminho observado entrega bytes de GetBody diretamente a attributevalue.MarshalMap. A causa exata ainda deve ser confirmada em uma correção separada.

KnownCreateFailure registra o 500 atual e deve ser revisto na correção. O SDK inseriu o item com condição de inexistência. Consulta pela API retornou 200 com os dados esperados, exclusão retornou 200 e nova consulta retornou 404. O sucesso da caracterização não significa que o create funciona.
