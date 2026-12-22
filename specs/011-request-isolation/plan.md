# Plano — Isolamento concorrente

Disparar goroutines com barreira comum e comparar o resultado de um mapa após preservação do corpo. Rodar com detector de corridas.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em tests/integration/isolation_test.go. Execute da raiz e registre resultados em exec.md.

    go test -race ./tests/integration -run TestIsolation

## Procedimento complementar

Registrar os spans em memória, conferir a tag order de cada trace e restaurar o tracer global.
