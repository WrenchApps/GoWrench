# GW-08 · Interrupção de mapas após erro
- [x] T001 [US1] Implementar em app/handlers/http_contract_map_handler.go, tests/integration/contracts_test.go. Interromper a transformação no primeiro erro de format ou math, tanto com sequence quanto na ordem padrão. Reutilizar o caminho de erro do handler. Testar before, after e erro no meio da lista.
- [x] T002 [US1] Verificar em app/handlers/http_contract_map_handler.go, tests/integration/contracts_test.go. Em math: ["cost.total*2"] seguido de concatenate, um valor ausente, nulo ou incompatível deve retornar 500 text/plain sem panic nem resultado parcial. Preservar objetos e listas válidos nos dois modos de ordenação.
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
