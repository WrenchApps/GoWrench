# Plano — GW-02

Reutilizar ExtendContext do RedSync e verificar o token ao gravar. Usar renovação periódica por operação, com cancelamento e espera antes de liberar o lock. Gravar somente se o resultado ainda não existir. Evitar comandos entre slots diferentes em Redis Cluster. Aumentar um timeout fixo apenas deslocaria o problema.

## Constitution Check

I–IV: manter manifestos, sequência e respostas. V–VI: não compartilhar estado entre requisições, não expor tokens, registrar erros e encerrar os recursos. VII–VIII: testar em Redis descartável, sem novas dependências. Reavaliar a compatibilidade com a revisão anterior e o caso de resposta perdida.
