---
name: gowrench-http
description: Alterar o fluxo HTTP do GoWrench, roteamento, autenticação, rate limit, idempotência, cache, resposta ou telemetria de requisições.
---

# Cadeia HTTP do GoWrench

Acompanhe o registro em `app/startup/startup_api_endpoints.go`, a montagem em `app/handlers/http_chain.go` e a execução em `app/handlers/request_delegate.go`. A montagem e a busca usam `GetChainKey` com método e rota configurados. Ao mudar rotas, confira também `app/handlers/mux_case_insensitive_handler.go`.

## Ordem e estado

- Preserve a sequência de `BuildChain` salvo mudança intencional. Começa com `HttpFirstHandler`, passa por autorização, rate limit e idempotência quando habilitados, executa `actionId` ou a lista ordenada `flowActionId` e termina em `HttpLastHandler`. Cada action pode ter mapeamentos antes e depois.
- A cadeia é compartilhada. Guarde dados por requisição em `WrenchContext` e `BodyContext`. Evite mutar settings ou guardar estado do cliente no handler.
- Em handlers de action, siga a guarda de `func_hash_handler.go` com `(!HasError || RunEvenIfFlowHasError) && !HasCache && !Unauthorized`. Mesmo quando a guarda impedir o trabalho, encaminhe para `Next.Do` uma única vez quando houver próximo handler. Preserve o contexto dos spans e finalize os spans criados.
- Confira `app/handlers/auth_validator_handler.go` para erros. Registre a falha no contexto e preencha status, conteúdo e corpo. A escrita final ocorre em `HttpLastHandler`. O delegate usa o status do body para métricas e atributos após a cadeia.

## Regressões

Use `httptest.NewRecorder` e um handler de teste que conte chamadas. Confira status, headers, corpo e efeitos externos em sucesso e falha. Para autenticação, cubra rota anônima, credencial inválida (401), JWT válido sem permissão (403) e acesso autorizado. Confira que as recusas chegam à resposta final e à telemetria. Para idempotência, verifique que o retorno em cache evita repetir a operação.

## Cliente e respostas simuladas

- Para 401 e 403, confira `SetUnauthorized()` além do erro e do status. Teste uma action de recuperação após a recusa e confirme zero chamadas externas.
- Em `app/handlers/http_request_client_handler.go`, confira `http.request.tlsId`, `service.hideBodyLogs` e a propagação de headers. O cliente remove o prefixo de `service.configs.httpHeadersPrefixPropagation` (padrão `x-gowrench-`). Confira colisões com os headers configurados e o destino dos valores.
- Todo `httpRequestMock` exige `http.mock.statusCode`, inclusive com `mirrorBody`. O valor passa por `GetCalculatedValue` e conversão para inteiro. Teste código literal, status calculado e expressão inválida antes de confiar na escrita final. O mock substitui o mapa de headers.
