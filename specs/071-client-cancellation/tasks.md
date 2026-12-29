# GW-11 · Cancelamento HTTP
- [x] T001 [US1] Implementar em app/handlers/http_request_client_handler.go, tests/integration/transport_test.go. Propagar cancelamento e prazo ao cliente HTTP sem cancelar a persistência do recibo no Redis. Conferir proxy e action direta.
- [x] T002 [US1] Verificar em app/handlers/http_request_client_handler.go, tests/integration/transport_test.go. Quando o cliente desconecta, o destino HTTP deve observar o cancelamento antes de um segundo. Manter o trace e a finalização de idempotência.
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
