# Plano — Carga HTTP

Usar k6 no Docker em rede interna com o fluxo de exemplo. Conferir status, header e corpo. Manter a carga fora do fluxo padrão dos PRs.

## Constitution Check

Respeitar contratos públicos e preservar o fluxo de produção (I–IV). Isolar recursos
compartilhados, usar dados sintéticos e verificar efeitos observáveis (V–VII).
Preferir ferramentas existentes ou um executor de teste isolado (VIII).

## Verificação

Arquivo principal em tests/load/run.ps1. Execute da raiz e registre resultados em exec.md.

    ./tests/load/run.ps1 smoke

## Procedimento complementar

Rodar ./tests/load/run.ps1 all. Observar o efeito de até 80 usuários virtuais e executar cinco minutos de estabilidade com cinco usuários.
