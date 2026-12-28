# GW-14 · Datas com fuso horário
- [x] T001 [US1] Implementar em app/contexts/command_context.go, tests/integration/values_test.go. Interpretar RFC3339 antes de substituir T. Normalizar para UTC e preservar os formatos legados sem fuso.
- [x] T002 [US1] Verificar em app/contexts/command_context.go, tests/integration/values_test.go. Para format.date: ["day:dd/MM/yyyy"], 2024-03-01T00:15:00+02:00 deve retornar 29/02/2024 em UTC. Validar offsets negativos, Z, ano, formatos anteriores e datas inválidas.
- [x] T003 [US1] Executar regressão e registrar evidências em exec.md
