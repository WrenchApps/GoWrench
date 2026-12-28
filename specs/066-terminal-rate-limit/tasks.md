# GW-05 · Bloqueio após limite excedido
- [x] T001 [US1] Implementar em app/handlers/http_rate_limit_handler.go, tests/external/services_test.go. Quando Redis nega a chamada, usar HttpLastHandler após registrar as métricas. Testar actionId, flowActionId com idempotência, e separar a recusa local dos erros HTTP da aplicação.
- [x] T002 [US1] Verificar em app/handlers/http_rate_limit_handler.go, tests/external/services_test.go. Com rateLimitId: once, burstLimit: 1 e uma requisição por minuto, a segunda chamada recebe 429, Retry-After e corpo text/plain rate limit exceeded. Nenhuma action extra mesmo com runEvenIfFlowHasError: true. Preservar recuperação após falha do destino.
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
