---
name: gowrench-testing
description: Criar ou revisar testes de caracterização e regressão do GoWrench, reproduzir a referência da RC e investigar diferenças de comportamento.
---

# Caracterização do GoWrench

Leia `tests/README.md` para executar a suíte. Registre a revisão observada e diferenças locais nos manifestos. Uma referência da main não confirma a versão implantada em clientes.

- Para expressões e seleção de corpo, siga `app/contexts/characterization_test.go`. Compare valores e tipos, incluindo ausência, nil, vazio, zero e falso.
- Para rotas, use `tests/integration/http_test.go`. Valide o manifesto antes de montar a cadeia. Restaure globais com `t.Cleanup` e mantenha esses testes seriais. Para chamadas externas use servidores locais de teste ou dependências descartáveis com dados fictícios.
- Compare status, presença e valor dos headers relevantes, corpo e efeitos observáveis. Compare JSON estruturalmente, salvo quando os bytes fizerem parte do contrato. Mantenha expectativas independentes da resposta em execução.
- Em caracterização, registre divergências sem corrigir produção ou regenerar expectativas automaticamente. Para uma mudança deliberada, registre o impacto e a justificativa antes de atualizar a referência. Confirme quais testes executaram e diferencie falhas de análise estática, ambiente e comportamento.
