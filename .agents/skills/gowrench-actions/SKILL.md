---
name: gowrench-actions
description: Implementar ou corrigir actions do GoWrench, incluindo tipos, handlers de integração, funções, DynamoDB, assinatura e passagem de body entre ações.
---

# Actions do GoWrench

Para uma transformação, acompanhe `ActionTypeFuncHash` até `app/handlers/func_hash_handler.go`. Para publicação com conexão, siga `ActionTypeKafkaProducer` até a validação cruzada, a inicialização em `app/startup/connections` e o handler. Use a família mais próxima da tarefa.

## Registrar uma action

- Em `app/manifest/action_settings/action_settings.go`, adicione a constante `ActionType` com valor YAML em camelCase e inclua-a na lista aceita por `ActionSettings.Valid`. Reaproveite o bloco existente quando couber. Verifique se a falta do bloco exigido pelo tipo produz erro antes de qualquer acesso a ponteiros.
- Implemente `Do` e `SetNext` conforme `app/handlers/http_handler.go`. Em `buildChainToAction` de `app/handlers/http_chain.go`, conecte o handler entre os triggers before e after, atribua `ActionSettings` e avance `currentHandler`. Um tipo aceito sem esse registro pode ser ignorado na execução.
- Para parâmetros dinâmicos, use `contexts.GetCalculatedValue` com os contextos da requisição e a action. Confira o tipo retornado antes de converter.

## Dados do fluxo

Em `app/contexts/body_context.go`, `GetBody(settings)` retorna `([]byte, error)`. Trate o erro de referência ausente antes de produzir efeitos. Sem `body.use` ou com `{{bodyContext.currentBody}}`, lê o corpo atual. Para resultados de transformação, use `SetBodyAction`. Com `body.preserveCurrentBody` ativo, o resultado fica guardado pelo ID da action e o corpo atual permanece intacto.

Teste a action isolada por `actionId` e em `flowActionId`. Num fluxo com duas ações, preserve o resultado da primeira, confira que o corpo corrente não mudou e leia o resultado pela referência na segunda. Confira também a ausência do bloco obrigatório e teste o tratamento de erros descrito abaixo.

## Integrações e erros

- Confira também `ActionSettings.checkTypes`. Teste blocos ausentes e subcampos ausentes separadamente. A validação do tipo pode ser alcançada depois de um acesso a ponteiro.
- Para `dynamodb`, rastreie `dynamodb.tableId` em `configAppDynamodb.yaml`, validação cruzada, `app/startup/connections/startup_dynamodb.go` e `buildChainToAction`. Teste a operação com uma tabela isolada e confira a implementação do comando no handler.
- Para `funcSignature`, acompanhe `func.sign` em `configAppSignature.yaml`, a referência em `keys` e a carga em `app/startup/keys`. Use material de teste descartável.
- No fluxo normal, pule efeitos após erro. Com `runEvenIfFlowHasError: true`, teste a recuperação e o status final. Mesmo com essa opção, cache e acesso negado impedem a execução.
