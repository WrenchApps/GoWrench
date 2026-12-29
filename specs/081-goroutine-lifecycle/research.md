# Revisão de propriedade
- main cancela o worker de credenciais, encerra o servidor e usa canais com buffer para resultados tardios. TestRefreshCancellation cobre requisição em curso.
- runWithRenewal cancela e aguarda a goroutine inclusive em panic. TestRenewalStopsWithAction cobre os três caminhos.
- JWKS interrompe o callback de cancelamento ao terminar. Exportadores têm Shutdown. Kafka compartilha writers por chave e fecha ao sair.
- Clientes NATS e Redis substituídos desaparecem dos mapas que Close percorre. Testar por estado dos clientes, evitando contagem global de goroutines.
