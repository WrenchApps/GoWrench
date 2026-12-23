# GW-02 — Renovação do lock de idempotência

## US1 (P0)

Como operador, quero evitar que uma operação longa seja repetida só porque passaram 20 segundos.

## Aceitação

- Manter o YAML, as chaves Redis, os cinco intentos e o intervalo de 500 ms. ttlInSeconds continua valendo apenas para a resposta salva.
- Com a primeira operação ainda ativa após 20 s, outro POST de mesma chave recebe 409 ao esgotar as tentativas. Após conclusão, reutilizar status, corpo e headers sem novo efeito.
- Se outra réplica adquirir a chave, a antiga não pode sobrescrever seu resultado. Falha de renovação deve ser observável e não deve modificar a resposta já processada.
- Parar a renovação ao sair, inclusive em erro e panic. Manter a janela de segurança já observada em GW-03 para resultado desconhecido.
- Sem promessa de execução única em partições de rede ou perda de resposta.
