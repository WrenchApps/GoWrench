# Próximas melhorias do guia Helm

- [x] P1 · Tornar a demonstração com dois Services compreensível para quem já tem uma API. Revisar docs/kubernetes.md e docs/pt-br/kubernetes.md mantendo o exemplo executável.

Começar explicando o caminho da requisição. O cliente chama o GoWrench, que encaminha o pedido para orders ou payments. Os dois servidores Node apenas devolvem o que receberam para que a pessoa confira o encaminhamento. Node não é uma dependência do GoWrench.

Separar a preparação opcional dos servidores de teste da instalação do gateway. Explicar quais URLs trocar para usar serviços próprios. Mostrar como conferir o destino pelo header X-Backend, o caminho e a consulta em orders e o corpo em payments. Indicar que o header pertence à demonstração e que a limpeza só vale para os recursos criados no teste.

Aceite: uma pessoa consegue identificar quando pular a simulação, prever as duas respostas e encerrar o teste sem remover serviços existentes.
- [ ] Repetir o roteiro completo em cluster descartável quando disponível.
