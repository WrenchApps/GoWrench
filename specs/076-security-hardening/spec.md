# Segurança HTTP e dependências
## US1 P1 GW-20
Operadores recebem status, método e autoridade sem credenciais, caminho, query, corpo externo ou detalhes brutos de transporte. Tags de trace sensíveis são omitidas. Resposta do consumidor permanece intacta.
## US2 P1 GW-21
Atualizar os módulos associados aos 39 alertas abertos, conferir versões resolvidas e validar build, testes e CI. Documentar migração de Go e pendências sem fechar alertas manualmente.
## US3 P1 GW-22
Com service.requireTLSVerification habilitado, recusar actions e credenciais com insecure antes de servir. Sem a opção, avisar e manter configurações existentes. Permitir HTTPS explícito no coletor OTLP preservando host:porta legado.
## US4 P1 GW-23
/hc preserva status HTTP e esquema, substitui detalhes internos por categorias públicas e recupera após falha. Sem dados do erro em logs de sondagem.
## Aceite
Testes com dados fictícios e regressão dos contratos anteriores. Fora do escopo Object Storage e alterações de autenticação dos consumidores.
US3. Usar a CA extra do manifesto em mTLS. Falhas de certificado, chave ou CA devem impedir o registro desse perfil e aparecer em /hc como tls.
US3. Com requireTLSVerification ativo e OTLP habilitado, exigir URL HTTPS explícita. Sem a política, preservar host e porta legados com aviso.
