# Inicialização concorrente do RedSync

## US1 (P1)

Como operador, quero que pedidos simultâneos após a inicialização compartilhem uma instância RedSync por conexão sem disputa de dados.

## Critérios de aceitação

Com oito POSTs simultâneos de IDs distintos na rota /orders, exigir oito respostas 201 com recibos e um efeito por ID. A suíte deve falhar para qualquer corrida. Preservar isolamento de conexões, duração do lock, cache e YAML.
A mesma inicialização deve reutilizar clientes HTTP por configuração, isolando opções TLS de clientes diferentes.
