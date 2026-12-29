# GW-45 · Ciclo de vida de goroutines

## US1 · P1 · Evitar clientes órfãos
Como mantenedor quero que uma segunda carga sequencial do mesmo ID durante a inicialização libere o cliente anterior. Redis e NATS antigos devem estar fechados após substituição bem-sucedida. JetStream deve publicar pelo cliente atual. Falha na criação deve preservar o anterior.

## US2 · P2 · Encerramento limitado
Como operador quero que a espera do shutdown respeite o prazo e que a goroutine de limpeza consiga terminar mesmo quando o chamador já saiu. Testar com sincronização determinística. Sem recarga concorrente, nova configuração ou alteração do fluxo HTTP.
