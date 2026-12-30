# Plano 1.2 · rc/1.2
Base 6db5d34, PR único. US1 flow.parallel, concorrência limitada, contexts locais e resultado via bodyContext.actions. US2 encadeamento em GetCalculatedValue, reutilizando conversões de mapas e transformações de texto. US3 responseSchemaId e projectResponse após actions, antes de HttpLastHandler. Schema existente e decodificação JSON estrita. Testes de handlers, HTTP, manifests e detector de concorrência.
## Constitution Check
I–IV · Configuração opcional, IDs validados no manifesto combinado, sem nova action ou dependência. V–VIII · Estado isolado, limitar concorrência, esperar operações iniciadas, não registrar conteúdo, verificar erros e operação legada. Documentar flow, maps, security-schemas, configuration, reference, examples, fields, releases, llms.txt e YAML local nos dois idiomas.
Revisão após implementação · Mantidas as restrições da Constitution, com cobertura HTTP, detector de corrida, catálogo de actions e exemplo local bilíngue.
