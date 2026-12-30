# Execução
- RC 1.2 criada da main bcd0e28. Docker publicou 1.2-rc.123. CI passou, Regression falhou em TestBrokerRecovery/after/Kafka antes das alterações. Solicitada reexecução.
- setup-plan, setup-tasks e check-prerequisites executados. actionlint 1.7.7 passou nos quatro workflows.
- O comparador inicialmente não incluía storage no arquivo de compilação. Incluído o pacote e reexecutado tests/versions/compare.ps1 com -OriginalExamples. Oito respostas iguais na base.
- node --test tests/docs/*.test.cjs passou em cinco casos (incluindo portal montado com três versões simuladas). Cinco TestDocs passaram em Go 1.26 Docker.
- Limites — a prévia da RC fica como artefato até a promoção à main. Pages está em main/docs. Migrar para Actions após promoção. Produção exige revisores em production, ambiente ainda ausente. Nenhuma publicação oficial, aprovação ou troca de configuração externa nesta execução.
