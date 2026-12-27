# GW-07 — Falhas no transporte HTTP

## US1 (P1)

Como consumidor quero uma resposta HTTP controlada quando o destino não responde por completo.

## Critérios de aceitação

Para falha de conexão ou resposta incompleta, retornar 502 Bad Gateway sem detalhes internos. Manter status e conteúdo de respostas completas. Preservar o lock temporário após envio sem resposta.
