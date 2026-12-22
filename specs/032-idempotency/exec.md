# Execução — Idempotência avançada

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `./tests/external/run.ps1 core`. Serviços descartáveis em rede interna do Compose.

TestServices/RetryAfterFailure retornou 503, 201 e 201 com duas tentativas no destino. Expiration confirmou o TTL configurado de 60 s e reduziu a validade no Redis descartável para 1 s antes de verificar nova execução. O manifesto exige pelo menos 60 s.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
