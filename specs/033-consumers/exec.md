# Execução — Isolamento entre consumidores

Base `c402127`, Go 1.23 em Docker. Arquivos Go formatados com `gofmt -w`.
Passou `./tests/external/run.ps1 core`. Serviços descartáveis em rede interna do Compose.

TestServices/ConsumerKeys observou uma única chamada e resposta reutilizada entre X-Tenant distintos quando X-Order era igual ou ausente. A chave usa apenas X-Order neste manifesto. Com a:42 e b:42 houve respostas distintas. Isso depende de como o consumidor compõe a chave.

A referência descreve o comportamento observado. Correções de produção ficam fora desta entrega.
