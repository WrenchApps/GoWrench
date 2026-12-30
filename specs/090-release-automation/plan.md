# Plano
1.2 · feature/release-automation → rc/1.2 (base bcd0e28). Um PR. A automação central de Pages e a publicação manual passam a funcionar após promoção à main.
Constitution — simplicidade e compatibilidade. Usar Node nativo, gh, Git, Docsify, Docker e tests/versions/compare.ps1 existentes. Sem alterações ao runtime.
Recompor artefato Pages a partir de main, RCs com build concluído e tags oficiais, mantendo catálogo de rotas. Derivar notas de PRs mesclados. Validar comparação no CI e antes da publicação. Documentar configuração do Pages, aprovação, exemplos de tags e limitações em releases PT-BR/EN e llms.txt.
