# Plano de caracterização do GoWrench

Referência [001](spec.md) · 2026-12-21 · main em 7972005 com os ajustes locais registrados em tests/README.md.

## Objetivo e sequência

1. Expandir os casos em memória para manifestos combinados, interpolação, mapas e sequência de execução.
2. Observar requisições HTTP em loopback, proxy, falhas, recuperação e autorização JWT e HMAC.
3. Em uma suíte optativa, testar limite de requisições com Redis e entrega de mensagens com NATS.
4. Repetir a suíte local em ordem variável, executar a suíte externa em rede descartável e comparar o resultado de todos os pacotes com os dois diagnósticos conhecidos.

## Constitution Check

Preservar YAML, comportamento e cadeia (I–III). Exercitar validação antes da montagem (IV).
Isolar estado compartilhado e usar apenas dados fictícios (V–VI). Testar sem mudanças na aplicação,
com Go 1.23, httptest e dependências já presentes (VII–VIII). Após o desenho, nenhuma exceção necessária.

## Organização e limites

Testes de roteamento em tests/integration. Serviços em tests/external com tag external.
A amostra cobre duas integrações reais. Kafka, SNS, DynamoDB e as versões específicas de clientes
exigem cenários próprios. Ver [decisões](research.md), [dados](data-model.md),
[contratos](contracts/regression.md) e [execução](quickstart.md).
