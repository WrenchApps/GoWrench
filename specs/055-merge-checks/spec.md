# Bloqueio de merge por testes

## US1 (P1)

Como mantenedor, quero impedir merges na main com testes pendentes, ausentes, cancelados ou com falha.

## Critérios de aceitação

Exigir os sete jobs de CI e Regression emitidos pelo GitHub Actions na revisão atualizada, sem dispensas. Preservar as demais regras e não fazer merge de validação.
