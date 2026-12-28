# Estabilização do GoWrench / GoWrench stabilization

**Base d10f626 · Specs 001–052 · [Testes / Tests](tests/README.md)**

Os 15 itens foram registrados na base original. As linhas indicam as correções posteriores. São observações de laboratório, sem confirmação nas instalações dos clientes. A coluna de evidência leva ao cenário e ao comando. Um teste de caracterização pode passar reproduzindo um defeito.

These 15 items were recorded at the original baseline. Individual rows link subsequent fixes. These are lab observations, unverified on customer installations. Evidence links give the scenario and command. A characterization test can pass while reproducing a defect.

| ID | Prioridade / Priority | Evidência / Evidence | Impacto e critério de saída | Impact and exit criterion |
| --- | --- | --- | --- | --- |
| GW-01 | P0 | [TestCluster/ColdStart](specs/044-cold-start/exec.md) · [TestParallelPayload](specs/050-parallel-payload/exec.md) · [Resolvido / Fixed #85](https://github.com/WrenchApps/GoWrench/pull/85) | As primeiras chamadas disputam os mapas de RedSync e clientes HTTP e podem encerrar o processo. Exigir oito recibos sem corrida. | Initial requests race on the RedSync and HTTP client maps and may terminate the process. Require eight receipts with no race. |
| GW-02 | P0 | [Reprodução / Reproduction](specs/047-lock-expiry/exec.md) · [Correção / Fix 056](specs/056-renew-idempotency-lock/exec.md) | O lock agora é renovado enquanto a operação está ativa. A réplica anterior não sobrescreve o recibo da nova. Perda de resposta segue em GW-03. | Active operations renew the lock. Stale owners cannot overwrite the new receipt. Lost responses remain tracked in GW-03. |
| GW-03 | P0 | [TestCluster/LostResponse](specs/045-lost-response/exec.md) · [Mitigação opcional / Optional mitigation 058](specs/058-unknown-result/exec.md) | Após EOF, a repetição pode duplicar um efeito confirmado no destino. Definir reconciliação com o destino antes de repetir. | After EOF a retry may duplicate an upstream effect. Define how to reconcile the outcome with the upstream before retrying. |
| GW-04 | P0 | [Reprodução / Reproduction](specs/033-consumers/exec.md) · [Mitigação / Mitigation 065](specs/065-scoped-idempotency/exec.md) | Ativar `scope` com identidade verificada. Sem essa opção chaves iguais ou ausentes ainda compartilham respostas. | Enable `scope` with a verified identity. Without it, identical or missing keys still share responses. |
| GW-05 | P0 | [Reprodução / Reproduction](specs/025-error-propagation/exec.md) · [Correção / Fix 066](specs/066-terminal-rate-limit/exec.md) | O limite encerra a chamada com 429 e Retry-After antes de executar actions de recuperação. | The rate limiter returns 429 and Retry-After before recovery actions can run. |
| GW-06 | P0 | [Reprodução / Reproduction](specs/034-rotation/exec.md) · [Correção / Fix 067](specs/067-jwks-rotation/exec.md) | O cache é atualizado por URL após expiração ou kid desconhecido. | Per-URL caches refresh on expiry or unknown kid. |
| GW-07 | P1 | [TestResilience/offline](specs/013-resilience-testing/exec.md) · [Correção / Fix 057](specs/057-http-transport-errors/exec.md) | Falha de transporte agora retorna 502 sem acessar resposta nula. | Transport errors now return 502 without accessing a nil response. |
| GW-08 | P1 | [Reprodução / Reproduction](specs/020-contract-maps/exec.md) · [Correção / Fix 068](specs/068-contract-math-errors/exec.md) | Falhas de cálculo e formatação interrompem o mapa com HTTP 500, sem retornar listas parciais. | Calculation and formatting errors stop the map with HTTP 500 and no partial list. |
| GW-09 | P1 | [Reprodução / Reproduction](specs/027-dynamodb/exec.md) · [Correção / Fix 069](specs/069-dynamodb-crud/exec.md) | Escritas e listagem paginada passaram no DynamoDB Local. Revisar rotas list sem partição. | Writes and paginated lists passed on DynamoDB Local. Review unpartitioned list routes. |
| GW-10 | P1 | [TestShutdownInFlight](specs/042-shutdown/exec.md) · [Correção / Fix 070](specs/070-graceful-shutdown/exec.md) | SIGTERM e SIGINT interrompem novas conexões e aguardam as requisições ativas. | SIGTERM and SIGINT stop new connections and wait for active requests. |
| GW-11 | P1 | [TestClientCancellation](specs/035-cancel/exec.md) · [Correção / Fix 071](specs/071-client-cancellation/exec.md) | O cancelamento do cliente interrompe a chamada HTTP em andamento no proxy e na action `httpRequest`. | Client cancellation interrupts the in-flight HTTP call in proxy routes and `httpRequest` actions. |
| GW-12 | P2 | [TestHealthStartup](specs/031-startup/exec.md) · [Correção / Fix 072](specs/072-health-recovery/exec.md) | O `/hc` volta a responder 200 na primeira consulta após a remoção do último erro. | `/hc` returns 200 on the first probe after the last error clears. |
| GW-13 | P2 | [TestMappedValues](specs/038-precision/exec.md) | Operações alteram 9007199254740993 e expõem arredondamento decimal. Definir precisão e comparar JSON sem converter a referência para float64. | Math changes 9007199254740993 and exposes decimal rounding. Define precision and compare JSON without converting the reference to float64. |
| GW-14 | P2 | [TestMappedValues](specs/039-dates/exec.md) | Datas com +02:00 e -03:00 retornam 500. Definir fuso de saída e verificar viradas de dia e UTC. | Dates with +02:00 and -03:00 return 500. Define the output zone and verify day boundaries and UTC. |
| GW-15 | P1 | [TestLegacy](specs/014-yaml-backward-compatibility/exec.md) | O mock antigo com mirrorBody sem statusCode falha na validação. Definir compatibilidade ou migração e comparar com 9df8b01. | Legacy mirrorBody without statusCode fails validation. Define compatibility or migration and compare with 9df8b01. |

## Roadmap

1. **P0 · Crítica / Critical** — Começar por GW-01 na spec 054. Tratar GW-02 e GW-03 separadamente, pois renovar o lock não resolve um resultado desconhecido no destino. Revisar isolamento, limites e rotação antes da RC.
2. **P1 · Alta / High** — Eliminar panics, validar DynamoDB e o ciclo HTTP. Conferir GW-15 antes de atualizar manifestos antigos.
3. **P2 · Média / Medium** — Definir contratos numéricos e de data. Elevar prioridade se o uso real envolver valores financeiros ou identificadores afetados.

Para fechar cada item, registrar spec, PR e evidência na linha, exigir o comportamento corrigido no teste e executar a regressão. Para a RC, resolver P0, comparar a revisão instalada com a candidata, repetir os [perfis de carga](specs/016-load-testing/exec.md) e documentar migração, riscos restantes e retorno à versão anterior.

1. **P0** — Start with GW-01 in spec 054. Handle GW-02 and GW-03 separately because lock renewal cannot resolve an unknown upstream outcome. Review isolation, limits and rotation before the RC.
2. **P1** — Eliminate panics and validate DynamoDB and HTTP lifecycle behavior. Check GW-15 before upgrading legacy manifests.
3. **P2** — Define numeric and date contracts. Escalate if affected identifiers or monetary values are in use.

To close each item, record its spec, PR and evidence in the row, enforce the corrected behavior in the test and run regression checks. Before the RC, resolve P0, compare the installed and candidate revisions, repeat the [load profiles](specs/016-load-testing/exec.md) and document migration, residual risks and rollback.
