# Plano — Compatibilidade YAML

Congelar exemplo anterior a 7972005, comparar validação e execução. Manter uma verificação estrita separada para a incompatibilidade conhecida.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em tests/integration/legacy_test.go. Execute da raiz e registre resultados em exec.md.

    go test ./tests/integration -run TestLegacy

## Procedimento complementar

Executar com GOWRENCH_STRICT_REGRESSION=1 para distinguir o resultado esperado da falha conhecida, conforme tests/README.md.
