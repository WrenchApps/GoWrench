# GW-43 e GW-44

## US1 · P1 · Análise estática
Eliminar os 19 diagnósticos e a lista de exceções. O CI deve falhar com qualquer novo diagnóstico. Preservar manifests, mensagens HTTP e resultados dos mapas.

## US2 · P1 · Cancelamento
Requisições já canceladas não devem publicar no NATS nem gravar no DynamoDB. Propagar prazos e spans durante operações canceláveis. Manter a cadeia de idempotência independente e comprovar operações normais nos mesmos serviços.
