# GW-32 a GW-36 | Resiliência e concorrência
## US1 P1 — Mensageria e erros
SNS e Kafka devem observar cancelamento e prazo do cliente preservando o span. Respostas de sucesso e recuperação configurada continuam. Falha de publicação retorna 500 text/plain com mensagem estável, sem detalhes internos. Cancelar não garante que o broker não recebeu a mensagem.
## US2 P1 — Ciclo de vida
SIGTERM/SIGINT interrompem renovação de tokens mesmo durante uma chamada. Drenar pedidos antes de liberar conexões e finalizar telemetria com prazo limitado. Acesso concorrente ao mesmo produtor deve reutilizar uma instância por conexão e tópico.
## US3 P2 — Circuit breaker
http.request.circuitBreaker.enabled ativa estado por action e processo, compartilhado por rotas. Padrões failureThreshold 5, openTimeout 30s e halfOpenRequests 2. Falhas de transporte, prazo externo e 5xx consecutivos abrem o circuito. Cancelamentos do cliente são neutros. 4xx confirma disponibilidade. Aberto recusa com 503 sem chamar destino. Após o prazo, admitir somente o número configurado de sondas. Qualquer falha reabre, todos os sucessos fecham. Sem retry. Respostas em voo antigas não alteram nova geração.
## Aceite
Sem configuração manter o comportamento anterior, validar valores não positivos na carga. Medir custo local e executar testes de concorrência, falha, recuperação, proxy e action direta. Sem Object Storage.
