# Decisões

A validação completa depende da configuração global. Reutilizar a montagem serial dos exemplos
e restaurar o estado após cada caso evita que uma rota contamine outra.
O cache JWKS dura o processo. Usar um emissor temporário por processo de teste permite repetições.
Redis e NATS mantêm estado de conexão, por isso os testes externos rodam em processo separado
com rede interna e serviços descartáveis. A entrega é confirmada por um consumidor independente.
