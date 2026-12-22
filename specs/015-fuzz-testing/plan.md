# Plano — Entradas inesperadas

Usar fuzzing nativo com sementes, entradas limitadas e valores YAML serializados como dados.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em app/contexts/fuzz_test.go. Execute da raiz e registre resultados em exec.md.

    go test ./app/contexts -run Fuzz

## Procedimento complementar

Executar ambos os alvos na CI por cinco segundos com dois workers, além das sementes da suíte normal.
