# Plano — Cobertura de código

Instrumentar os pacotes de app na execução local, incluindo integração em memória. Publicar artefatos sem meta bloqueante.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em .github/workflows/regression.yaml. Execute da raiz e registre resultados em exec.md.

    go test -coverpkg=./app/... -coverprofile=coverage.out ./app/... ./tests/integration

## Procedimento complementar

Publicar perfil, texto por função e HTML no job coverage e escrever o total no resumo do GitHub Actions.
