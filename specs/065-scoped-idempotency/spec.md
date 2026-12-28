# GW-04 · Idempotência por empresa
## US1 (P1)
Como empresa quero que minhas respostas nunca sejam reutilizadas por outra empresa com o mesmo pedido.
## Aceite
Com scope: "{{wrenchContext.request.headers.X-Tenant}}" e key: "{{wrenchContext.request.headers.X-Order}}", o mesmo pedido em A e B deve gerar dois efeitos e replays independentes. Sem empresa ou chave, retornar 400 sem ação. Preservar manifests sem scope.
A autenticação do gateway e a migração de dados antigos ficam fora do escopo.
