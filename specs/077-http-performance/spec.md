# Performance HTTP e mapas GW-24 a GW-30
## US1 P1 — Proxy
Com api.endpoints[].streamResponse: true em proxy HTTP simples, receber o início da resposta antes do término externo. Preservar headers configurados e cancelamento. Se houver falha após o início, interromper o fluxo. Sem opção preservar 500/502/504 e limites. Rejeitar configuração que exija ler a resposta inteira. Nunca encaminhar entrada parcial.
## US2 P1 — Expressões
Repetir consultas JSON no corpo atual e preservado, inclusive índices, sem nova conversão de todo o documento por campo. Alterações devem invalidar resultados. Preservar as operações de mapas e evitar compartilhar valores mutáveis.
## US3 P2 — Recursos
Reutilizar conexões por perfil TLS, limitar conexões ociosas, reduzir alocações por pedido e no /hc preservando a detecção imediata de falhas e recuperação.
## Aceite
Comparar benchmarks Go 1.26 na mesma máquina antes e depois. Executar regressão, concorrência e testes de fluxo progressivo. Sem Object Storage.
