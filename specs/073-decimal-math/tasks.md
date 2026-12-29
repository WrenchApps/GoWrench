# GW-13 · Precisão de números nos mapas
- [x] T001 [US1] Implementar em app/contexts, app/handlers/http_contract_map_handler.go, tests/integration/values_test.go. Ler números JSON sem passar por float64 nos mapas com math. Usar aritmética decimal exata para operações finitas e limitar divisões periódicas. Comparar JSON por UseNumber.
- [x] T002 [US1] Verificar em app/contexts, app/handlers/http_contract_map_handler.go, tests/integration/values_test.go. Para math: ["cost.total*3"], 0.1 resulta em 0.3. Multiplicar 9007199254740993 por 1 preserva o inteiro. Validar lista, sequência e divisão.
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
