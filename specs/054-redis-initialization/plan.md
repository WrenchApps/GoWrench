# Plano — Inicialização concorrente do RedSync

Usar sync.Mutex apenas para consulta e criação no mapa local, sem segurar a trava durante chamadas Redis. Não alterar o lock distribuído nem as falhas independentes das specs 045 e 047. Reutilizar o cenário da spec 044 e testar identidade por ID com -race. Preferir trava simples a duplicar criação concorrente com LoadOrStore.

## Constitution Check

Preservar YAML, validação, ordem de handlers e respostas (I–IV). Limitar o escopo ao problema observado, sem novas dependências ou dados de clientes (V–VIII). Reavaliado após o desenho, sem desvios.
A execução após a proteção do RedSync revelou outra corrida em GetHttpClient. Usar mutex independente para a criação no mapa HTTP e clonar a configuração TLS antes de aplicar a opção de cada cliente. Não manter mutex durante I/O.
