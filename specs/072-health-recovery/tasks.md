# GW-12 · Recuperação do health check
- [x] T001 [US1] Implementar em app/startup/initial_page.go, app/startup/token_credentials, app/startup/health_test.go. Calcular a resposta por requisição e sincronizar a publicação de erros de renovação. Não iniciar novas conexões a cada sonda.
- [x] T002 [US1] Verificar em app/startup/initial_page.go, app/startup/token_credentials, app/startup/health_test.go. GET /hc retorna 200, 500 e novamente 200 quando uma falha aparece e é removida. Preservar JSON e responder a sondagens concorrentes.
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
