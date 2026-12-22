# Plano — Observabilidade

Usar exporter de spans e leitor de métricas em memória. Restaurar globais e conferir atributos por requisição.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em tests/integration/observability_test.go. Execute da raiz e registre resultados em exec.md.

    go test ./tests/integration -run TestObservability

## Procedimento complementar

Comparar os spans iniciados e encerrados e o histograma gowrench_http_server_duration_ms tanto na recusa HMAC quanto no sucesso.
