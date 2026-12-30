# Guia de expressões e próximas features de Contract Maps

## Cenários de aceitação
1. P1 · Quem configura uma API encontra pelo portal ou llms.txt um YAML local, envia um pedido com nome vazio e recebe guest, mantendo zero e false.
2. P1 · Quem troca o header ou omite o nome consegue prever o resultado, distinguir ambiente de requisição e copiar um campo renomeado.
3. P2 · Quem planeja a próxima entrega encontra em specs/README.md a fila priorizada com riscos, critérios e escopo futuro separado do guia publicado.

## Requisitos e limites
Guias equivalentes em PT-BR e EN, respostas HTTP verificadas, sem serviços externos. Documentar limitações de listas e campos intermediários. Nenhuma mudança no motor, migração ou compromisso de versão para a fila.
4. P1 · Encontrar todos os exemplos publicados por objetivo e pré-requisito, copiar um YAML comentado e verificar o resultado. Auditar exemplos da raiz separadamente e priorizar manutenção.

## Extensão da entrega · CM01–CM08
A pedido do mantenedor, incluir as oito frentes no mesmo PR. Esta decisão substitui o limite inicial de documentação.
- P1 · Validar sequência exata e whenEquals na carga. Lista com item inválido falha sem publicar saída parcial, com diagnóstico sanitizado. Preservar mensagens HTTP anteriores de math e format.
- P1 · Reutilizar uma ordem única para mapas antigos. Preservar consultas ao corpo. Separar entrada original, raiz em transformação e item em operações explícitas.
- P2 · Permitir repetir passos e condicionar por status. Projetar campos permitidos, normalizar textos Unicode e converter escalares com erros previsíveis.
- P2 · Para pedidos com itens, somar e calcular média decimal e contagem. Em lista vazia produzir 0, null e 0. Validar exemplos e erros em HTTP.
O processo rejeita sequências inválidas antes de servir HTTP. A regra quando status for open deve produzir active com ou sem o prefixo bodyContext em whenEquals.
