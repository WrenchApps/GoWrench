# Compor respostas usando várias actions
P1 · Uma rota executa actions independentes em paralelo com a mesma entrada, preserva seus resultados por ID e só continua após a conclusão de todas. Falhas não publicam resultados parciais. Preservar bloqueios de acesso, erros e idempotência.
P1 · Quem escreve expressões pode normalizar e converter um valor com funções encadeadas, inclusive após um mapa e em decisões, mantendo os fallbacks existentes.
P1 · A pessoa declara um schema para JSON de saída. Pode remover campos não declarados antes da validação. Uma violação falha sem expor o conteúdo retornado. Sem novas opções o comportamento anterior permanece.
Aceite conjunto: GET de exemplo produz nome normalizado, preço e quantidade tipada, sem campos internos. Conferir erro por campo ausente e sobreposição real de chamadas HTTP.
