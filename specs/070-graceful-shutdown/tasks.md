# GW-10 · Encerramento gracioso
- [x] T001 [US1] Implementar em app/cmd/main.go, app/cmd/shutdown_test.go. Usar http.Server.Shutdown com prazo independente do sinal, fechar após timeout e testar no Linux com processo filho.
- [x] T002 [US1] Verificar em app/cmd/main.go, app/cmd/shutdown_test.go. SIGTERM e SIGINT devem fechar o listener, concluir a resposta 201 em andamento e sair normalmente. Forçar fechamento após SHUTDOWN_TIMEOUT_SECONDS (30 por padrão).
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
