# Execução — Carga HTTP

[Especificação](spec.md) · [Plano](plan.md) · [Tarefas](tasks.md) · [Código](../../tests/load/run.ps1)

Base local 6461788, Docker Desktop, Go 1.23.

    ./tests/load/run.ps1 smoke

Os cinco perfis de `./tests/load/run.ps1 all` passaram com k6 0.57.0 em rede interna, usando docs/examples/flow.yaml. Foram 57.906 requisições sem erros HTTP ou falhas nas verificações de status, cabeçalho e corpo.

| Perfil | Chamadas | Req/s aprox. | P95 (ms) | P99 (ms) |
| --- | ---: | ---: | ---: | ---: |
| smoke | 98 | 19,6 | 0,596 | 0,671 |
| load | 3.910 | 195,5 | 0,772 | 1,100 |
| stress | 12.718 | 508,7 | 0,580 | 0,856 |
| spike | 11.868 | 1.186,8 | 0,944 | 1,370 |
| soak | 29.312 | 97,7 | 0,660 | 0,875 |

Taxas calculadas a partir da duração nominal de cada perfil. O ensaio usa mocks em Docker Desktop com pausa de 50 ms por iteração. São observações locais de uma execução, sem garantia de capacidade em produção ou ausência de vazamento de memória.
