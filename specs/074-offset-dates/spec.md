# GW-14 · Datas com fuso horário
## US1 (P2)
Como operador quero um comportamento previsível e compatível com os manifests atuais.
## Aceite
Para format.date: ["day:dd/MM/yyyy"], 2024-03-01T00:15:00+02:00 deve retornar 29/02/2024 em UTC. Validar offsets negativos, Z, ano, formatos anteriores e datas inválidas.
Sem alterações nos contratos de mocks ou operações não relacionadas.
