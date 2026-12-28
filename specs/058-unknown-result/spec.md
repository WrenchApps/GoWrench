# GW-03 — Janela para resultado desconhecido

## US1 (P1)

Como operador quero evitar repetir um efeito quando o destino perde a resposta após receber a requisição.

## Critérios de aceitação

Ausente ou zero preserva o fluxo. Rejeitar negativos. Com a opção positiva, após 502 por perda de resposta, outra réplica retorna 409 sem executar até expirar. Respostas completas seguem o fluxo normal.
