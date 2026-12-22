# Plano — Resiliência HTTP

Usar servidores locais e registrar separadamente falhas de transporte. Impor limite de espera pelo cliente de teste.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em tests/integration/resilience_test.go. Execute da raiz e registre resultados em exec.md.

    go test ./tests/integration -run TestResilience

## Procedimento complementar

Usar canais para manter um pedido pendente sem depender de latência. Ao final dos grupos em tests/external, fechar os clientes de teste e conferir a resposta HTTP.
