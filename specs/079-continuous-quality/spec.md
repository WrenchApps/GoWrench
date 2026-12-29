# GW-37 a GW-42 · Qualidade contínua

## US1 · P1 · Proteger consumidores
Como mantenedor quero detectar regressões em PRs, main e semanalmente. GW-38 executa race em todos os pacotes padrão. GW-39 e GW-40 exigem govulncheck e staticcheck em jobs obrigatórios. Falhas impedem aprovação dos checks.

## US2 · P2 · Medir performance
GW-37 guarda amostras por revisão. GW-42 compara medianas de tempo, bytes e alocações na mesma máquina. Aumento acima de 10% gera aviso. Resultados incompletos devem ser identificados.

## US3 · P2 · Detectar degradação
GW-41 executa 30 minutos de carga semanal isolada, preservando o perfil local de cinco minutos. Falhas de contrato reprovam o job. Sem mudanças de runtime ou integração de storage.
