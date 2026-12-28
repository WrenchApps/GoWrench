# GW-04 · Idempotência por empresa
- [x] T001 [US1] Implementar em app/manifest/idemp_settings, app/handlers, tests/external/services_test.go. Separar o namespace no Redis e unir os valores com comprimento explícito. Usar header de gateway confiável ou claim de JWT autenticado via JWKS. Rejeitar configuração inválida e impedir recuperação após recusa.
- [x] T002 [US1] Verificar em app/manifest/idemp_settings, app/handlers, tests/external/services_test.go. Com scope: "{{wrenchContext.request.headers.X-Tenant}}" e key: "{{wrenchContext.request.headers.X-Order}}", o mesmo pedido em A e B deve gerar dois efeitos e replays independentes. Sem empresa ou chave, retornar 400 sem ação. Preservar manifests sem scope.
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
