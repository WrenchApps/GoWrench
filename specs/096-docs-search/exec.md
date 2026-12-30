# Busca na rc/1.2

- Base b005eba. setup-plan, setup-tasks e check-prerequisites. O portal já oferecia busca no menu lateral.
- Chrome local com Playwright temporário, arquivos da branch e scripts do portal. A busca por autenticacao encontrou o guia de acesso. responseSchemaId abriu a seção de oferta. Conferidos ausência de resultados, Escape com retorno de foco, /, acesso a exemplos em 360 × 700 sem rolagem horizontal no diálogo e mudança de PT-BR para EN sem resultados de outro idioma.
- A sugestão de campo foi movida da introdução para o próprio controle para não indexar a página inicial como resultado.
- Sem mudanças Go ou YAML. Não houve publicação de versão. A busca depende do carregamento do índice local do Docsify.
- node --test tests/docs/*.test.cjs passou nos 9 testes, incluindo montagem das versões. go test -count=1 -v ./tests/integration -run '^TestDocs' passou no Docker Go 1.26, incluindo TestDocsAIIndex.
