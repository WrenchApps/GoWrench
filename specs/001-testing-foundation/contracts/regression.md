# Contratos observáveis

| Cenário | Resultado verificado |
| --- | --- |
| Manifestos | Arquivos complementares funcionam nas duas ordens. Serviço duplicado falha. |
| Transformação | Renomear e remover campos conserva os demais valores em objeto e lista. |
| Chamada HTTP | Método, caminho, corpo, cabeçalhos e status do destino. |
| Proxy | Preservar método e consulta ao retirar o prefixo da rota. |
| Erro HTTP | Bloquear ação posterior comum e permitir recuperação explícita. |
| Autenticação | 401 sem autenticação, 403 sem autorização, 200 com credenciais válidas. |
| Redis | Primeira chamada aceita, segunda limitada com 429. |
| Idempotência | Três requisições com chaves A, A e B geram duas chamadas ao destino. |
| NATS | 204 e mensagem observada no assunto de teste. |
