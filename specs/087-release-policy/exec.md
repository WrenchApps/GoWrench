# Evidências
- `git rev-list --left-right --count origin/main...origin/rc/1.1.0-rc` retornou 86 e 0. RC histórica preservada.
- Revisão dos destinos em AGENTS.md e modelos. Features de 1.1.0 e 1.2.0 usam RCs distintas. Promoção segue para main e o hotfix parte da tag afetada.
- `git diff --check` passou. Mudança apenas de governança, sem alterações Go, workflows ou publicação de versão.
