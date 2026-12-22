# Execução — bloqueio de merge

Base d10f626. Alteração administrativa no GitHub, sem mudanças nos binários ou nos testes.

1. GET de `/repos/WrenchApps/GoWrench/rulesets` e dos checks do PR 85. A regra anterior main-rules estava desativada e permanece intacta.
2. POST de `/repos/WrenchApps/GoWrench/rulesets` criou [main-required-tests](https://github.com/WrenchApps/GoWrench/rules/30259595) em modo ativo para refs/heads/main. A proteção independe do merge deste registro.
3. GET de `rulesets/30259595` e `rules/branches/main` confirmou sete contextos, todos da integração GitHub Actions 15368, atualização obrigatória e lista de dispensas vazia. A conta de administração recebeu `current_user_can_bypass=never`.
4. GET de `pulls/85` confirmou `mergeable_state=blocked` no commit c8138bc com seis checks obrigatórios aprovados e external (core) em execução. Nenhuma tentativa de merge foi feita.

Os [nomes e limites da proteção](../../tests/README.md#testes-obrigatórios-para-merge) devem ser revistos ao mudar os jobs. O controle opera no resultado do job, sem inspecionar resultados individuais do Go.

Na mesma revisão do PR 85, o GitHub passou para `mergeable_state=clean` depois do sucesso dos sete checks. A validação foi somente por leitura.
