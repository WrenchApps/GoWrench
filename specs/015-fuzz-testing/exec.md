# Execução — Entradas inesperadas

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../app/contexts/fuzz_test.go)

Base local 6461788, Docker Desktop, Go 1.23.

    go test ./app/contexts -run Fuzz

Passou. O ensaio de cinco segundos por alvo com dois workers registrou 124.068 execuções de FuzzPreservedBody e 49.189 de FuzzActionManifest, incluindo entradas descartadas pelos limites.

Na primeira execução, o gerador de YAML não preservou um valor com UTF-8 inválido. O alvo de manifesto agora gera escalares UTF-8 delimitados e escapa os valores independentemente do codificador YAML. O alvo de corpos continua aceitando bytes arbitrários. O teste de manifesto cobre os campos do mock, sem tentar validar toda a gramática YAML.

Comandos — repetir `go test ./app/contexts -run '^$' -fuzz '^FuzzPreservedBody$' -parallel 2 -fuzztime=5s` com cada nome de alvo.
