# Notas de versão, exemplos e decisões no fluxo
P1 · Quem atualiza a API encontra novidades, correções, migrações e exemplos por versão no menu. Manter histórico e PRs gerados.
P1 · A pessoa escolhe entre 17 configApp*.yaml por objetivo, identifica dependências e pode validar os arquivos sem chamar integrações. Preservar caminhos consumidos.
P1 · Uma rota escolhe actions por if/then/else ou switch/cases/default e continua no passo seguinte. Só o ramo selecionado pode produzir efeitos. Validar referências, formato e conflitos na carga. Sem flow, preservar actionId e flowActionId.
Aceite · POST /shipping com express true ou false devolve express ou standard e X-Flow complete. GET /channel com store devolve pickup. Em caso de bloqueio não avaliar decisões. Links de exemplos ficam fixados na revisão do portal.
