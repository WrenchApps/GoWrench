# Plano — Comparação de versões

Construir os binários de revisões locais a partir de arquivos Git e usar os mesmos manifestos fictícios. Registrar diferenças e distinguir referências locais de versões implantadas.

## Constitution Check

Manter os contratos existentes e trabalhar em testes isolados, com dados fictícios e sem alterações
na aplicação (I–VIII). Conferir evidências antes de mudar expectativas.

## Execução

Implementar em `tests/versions/compare.ps1`. Executar da raiz com `./tests/versions/compare.ps1 -Baseline 9df8b01 -Candidate 7972005`.
Registrar resultados e pendências em [exec.md](exec.md).
