# Guia de produção

Use `production.yaml` como ponto de partida para chamadas de saída. Os tempos e tamanhos são exemplos. Substitua as duas origens fictícias, defina a [autenticação de entrada](security.md) e ajuste os limites à carga real.

```yaml
service:
  name: gateway
  version: "1"
  requireTLSVerification: true
  hideBodyLogs: true
  http:
    readHeaderTimeout: 5s
    readTimeout: 20s
    requestTimeout: 10s
    writeTimeout: 25s
    idleTimeout: 60s
    maxRequestBodySize: 1MiB
    maxResponseBodySize: 4MiB
  otel:
    enable: true
    collectorUrl: https://collector.example.invalid:4318
api:
  endpoints:
    - {route: /catalog, method: get, actionId: fetch}
actions:
  - id: fetch
    type: httpRequest
    http:
      request:
        method: get
        url: https://catalog.example.invalid/items
        circuitBreaker:
          enabled: true
          failureThreshold: 5
          openTimeout: 30s
          halfOpenRequests: 2
        headers:
          X-Request-ID: "{{wrenchContext.request.headers.X-Request-ID}}"
```

## Antes de liberar tráfego

1. **TLS** — Use HTTPS no destino e no coletor. `requireTLSVerification` rejeita exceções `insecure: true`. Configure o TLS de entrada no ponto de terminação da sua infraestrutura.
2. **HTTP** — Teste limites por rota, timeouts e respostas grandes. Quando o circuito abre, novas chamadas ao destino são suspensas até a janela de teste. Confira como tratar 503 e falhas parciais na [referência](reference.md).
3. **OpenTelemetry** — Use a origem OTLP sem caminho. Confira traces, métricas e logs no coletor após uma requisição. Evite dados pessoais em tags e segredos nos logs.
4. **Saúde** — Teste a saúde e uma rota real. Se `/hc` retornar 500, investigue a categoria antes de liberar tráfego.

```bash
curl -i http://127.0.0.1:9090/hc
curl -i http://127.0.0.1:9090/catalog
```

## Atualização e reversão

Guarde juntos a versão da imagem e o manifesto anterior. Atualize uma réplica e compare latência, erros e respostas com a versão anterior. Em caso de regressão, retire a réplica do tráfego e restaure o par anterior. SIGTERM inicia a drenagem. Configure o prazo do orquestrador acima de `SHUTDOWN_TIMEOUT_SECONDS` (padrão 30 s). Antes de repetir escritas, verifique o resultado no destino.

[Solução de problemas](troubleshooting.md)
