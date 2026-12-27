# Plano — GW-07 — Falhas no transporte HTTP

Preservar a cadeia, usar SetHasError3, registrar status efetivo e usar httptrace na action para distinguir falha após envio em rotas idempotentes. Não inferir se o efeito foi confirmado pelo servidor.

## Constitution Check

Manter YAML legado, validar opções locais e preservar a ordem dos handlers (I–IV). Estado por requisição, sem expor segredos. Testar efeitos no destino e reutilizar componentes existentes (V–VIII). Reavaliado após o desenho.
