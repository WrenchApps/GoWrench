# Plano — Idempotência simultânea

Sincronizar o início das chamadas no cenário Redis, medir efeitos com contador atômico e conferir os corpos retornados.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em tests/external/services_test.go. Execute da raiz e registre resultados em exec.md.

    ./tests/external/run.ps1 core

## Procedimento complementar

Usar uma rota com atraso controlado no serviço local. Conferir o contador antes e depois da troca de chave.
