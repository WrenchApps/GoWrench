# Plano
Go 1.23, net/http, yaml.v3. Primeiro reproduzir TestLegacy em modo estrito. Resolver status no mock. Converter limites durante a carga. Capturar limites por rota na cadeia, usar MaxBytesReader e finalizar cedo no HttpLastHandler. Usar prazo derivado por chamada e leitura limitada com um byte adicional no cliente. Não alterar cliente compartilhado.
## Constitution Check
I–IV e VIII. Opções locais, exemplos PT/EN, validação na carga sem dependências. V–VII. Estado por chamada, sem payload em erros, métricas do delegate e testes HTTP reais em loopback. Após desenho, sem desvios.

US4. No Linux, repetir apenas ECONNRESET do DialTimeout da sonda durante fechamento, sem alterar o servidor. Manter ECONNREFUSED obrigatório, limite de tempo e assertions de resposta e saída.
