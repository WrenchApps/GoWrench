# Regressão do GoWrench

[Busca no portal](096-docs-search/spec.md) · [Evidências](096-docs-search/exec.md)

[Paralelismo, expressões e respostas](095-parallel-response/spec.md) · [Evidências](095-parallel-response/exec.md)

[Notas de versão, exemplos e fluxos condicionais](094-conditional-flows/spec.md) · [Evidências](094-conditional-flows/exec.md)

[Contract Maps 1.2](093-contract-map-guides/backlog.md) · [Guia de expressões](093-contract-map-guides/spec.md)

[Integração de Object Storage](084-storage-integration/spec.md) · [Plano](084-storage-integration/plan.md) · [Tarefas](084-storage-integration/tasks.md) · [Evidências](084-storage-integration/exec.md).

[GW-51 a GW-60 · Portal de configuração](083-docs-portal/spec.md) · [Plano](083-docs-portal/plan.md) · [Tarefas](083-docs-portal/tasks.md) · [Evidências](083-docs-portal/exec.md).

[GW-46 a GW-50 · Recursos e desempenho](082-stability/spec.md) · [Plano](082-stability/plan.md) · [Tarefas](082-stability/tasks.md) · [Evidências](082-stability/exec.md).

[GW-45 · Ciclo de vida de goroutines](081-goroutine-lifecycle/spec.md) · [Plano](081-goroutine-lifecycle/plan.md) · [Tarefas](081-goroutine-lifecycle/tasks.md) · [Evidências](081-goroutine-lifecycle/exec.md).

[GW-43 e GW-44 · Staticcheck e cancelamento](080-static-context/spec.md) · [Plano](080-static-context/plan.md) · [Tarefas](080-static-context/tasks.md) · [Evidências](080-static-context/exec.md).

[GW-37 a GW-42 · Qualidade contínua](079-continuous-quality/spec.md) · [Plano](079-continuous-quality/plan.md) · [Tarefas](079-continuous-quality/tasks.md) · [Evidências](079-continuous-quality/exec.md).

[GW-32 a GW-36 · Resiliência](078-resilience/spec.md) · [Plano](078-resilience/plan.md) · [Tarefas](078-resilience/tasks.md) · [Evidências](078-resilience/exec.md).

[GW-24 a GW-30 · Performance HTTP e mapas](077-http-performance/spec.md) · [Plano](077-http-performance/plan.md) · [Tarefas](077-http-performance/tasks.md) · [Evidências](077-http-performance/exec.md).

[GW-20 a GW-23 · Segurança HTTP e dependências](076-security-hardening/spec.md) · [Plano](076-security-hardening/plan.md) · [Tarefas](076-security-hardening/tasks.md) · [Evidências](076-security-hardening/exec.md).

[GW-15 a GW-19 e GW-31 · Estabilidade HTTP](075-http-stability/spec.md) · [Plano](075-http-stability/plan.md) · [Tarefas](075-http-stability/tasks.md) · [Evidências](075-http-stability/exec.md).

[GW-14 · Datas com fuso horário](074-offset-dates/spec.md) · [Plano](074-offset-dates/plan.md) · [Tarefas](074-offset-dates/tasks.md) · [Evidências](074-offset-dates/exec.md).

[GW-13 · Precisão de números nos mapas](073-decimal-math/spec.md) · [Plano](073-decimal-math/plan.md) · [Tarefas](073-decimal-math/tasks.md) · [Evidências](073-decimal-math/exec.md).

[GW-12 · Recuperação do health check](072-health-recovery/spec.md) · [Plano](072-health-recovery/plan.md) · [Tarefas](072-health-recovery/tasks.md) · [Evidências](072-health-recovery/exec.md).

[GW-11 · Cancelamento HTTP](071-client-cancellation/spec.md) · [Plano](071-client-cancellation/plan.md) · [Tarefas](071-client-cancellation/tasks.md) · [Evidências](071-client-cancellation/exec.md).

[GW-10 · Encerramento gracioso](070-graceful-shutdown/spec.md) · [Plano](070-graceful-shutdown/plan.md) · [Tarefas](070-graceful-shutdown/tasks.md) · [Evidências](070-graceful-shutdown/exec.md).

GW-09 — [Operações DynamoDB](069-dynamodb-crud/spec.md) · [Plano](069-dynamodb-crud/plan.md) · [Tarefas](069-dynamodb-crud/tasks.md) · [Evidências](069-dynamodb-crud/exec.md).

GW-08 — [Erros de cálculo em mapas](068-contract-math-errors/spec.md) · [Plano](068-contract-math-errors/plan.md) · [Tarefas](068-contract-math-errors/tasks.md) · [Evidências](068-contract-math-errors/exec.md).

GW-06 — [Rotação de JWKS](067-jwks-rotation/spec.md) · [Plano](067-jwks-rotation/plan.md) · [Tarefas](067-jwks-rotation/tasks.md) · [Evidências](067-jwks-rotation/exec.md).

GW-05 — [Limite de requisições](066-terminal-rate-limit/spec.md) · [Plano](066-terminal-rate-limit/plan.md) · [Tarefas](066-terminal-rate-limit/tasks.md) · [Evidências](066-terminal-rate-limit/exec.md).

GW-04 — [Idempotência por empresa](065-scoped-idempotency/spec.md) · [Plano](065-scoped-idempotency/plan.md) · [Tarefas](065-scoped-idempotency/tasks.md) · [Evidências](065-scoped-idempotency/exec.md).

Correção de concorrência — [Inicialização do RedSync e dos clientes HTTP](054-redis-initialization/spec.md) · [Evidências](054-redis-initialization/exec.md).

A referência de produção analisada é o código de 7972005. Os testes usam dados fictícios.
Consulte [como executar](../tests/README.md) e a [base inicial](001-testing-foundation/spec.md).

| Etapa | Planejamento | Evidência |
| --- | --- | --- |
| [Kafka](002-kafka/spec.md) | [Plano](002-kafka/plan.md) | [Passou](002-kafka/exec.md) |
| [DynamoDB](003-dynamodb/spec.md) | [Plano](003-dynamodb/plan.md) | [Criação falhou](003-dynamodb/exec.md) |
| [SNS](004-sns/spec.md) | [Plano](004-sns/plan.md) | [Passou](004-sns/exec.md) |
| [TLS e assinatura](005-tls-signature/spec.md) | [Plano](005-tls-signature/plan.md) | [Passou](005-tls-signature/exec.md) |
| [Mapas avançados](006-maps/spec.md) | [Plano](006-maps/plan.md) | [Passou](006-maps/exec.md) |
| [Credenciais de serviço](007-credentials/spec.md) | [Plano](007-credentials/plan.md) | [Passou](007-credentials/exec.md) |
| [Desempenho](008-performance/spec.md) | [Plano](008-performance/plan.md) | [Medições](008-performance/exec.md) |
| [Regressão contínua](009-ci/spec.md) | [Plano](009-ci/plan.md) | [Validação local](009-ci/exec.md) |
| [Comparação de versões](010-versions/spec.md) | [Plano](010-versions/plan.md) | [Regressão confirmada](010-versions/exec.md) |

Priorize a compatibilidade de mocks sem statusCode e a criação no DynamoDB antes de considerar a RC pronta.

## Proteção adicional a partir de 6461788

Os cenários de caracterização registram as falhas existentes. Veja o [modo estrito](../tests/README.md) para verificar os contratos desejados.

| Especificação | Plano | Tarefas | Resultado |
| --- | --- | --- | --- |
| [Isolamento concorrente](011-request-isolation/spec.md) | [Plano](011-request-isolation/plan.md) | [Tarefas](011-request-isolation/tasks.md) | [Isolamento](011-request-isolation/exec.md) |
| [Idempotência simultânea](012-concurrent-idempotency/spec.md) | [Plano](012-concurrent-idempotency/plan.md) | [Tarefas](012-concurrent-idempotency/tasks.md) | [Redis](012-concurrent-idempotency/exec.md) |
| [Resiliência HTTP](013-resilience-testing/spec.md) | [Plano](013-resilience-testing/plan.md) | [Tarefas](013-resilience-testing/tasks.md) | [Falha de transporte](013-resilience-testing/exec.md) |
| [Compatibilidade YAML](014-yaml-backward-compatibility/spec.md) | [Plano](014-yaml-backward-compatibility/plan.md) | [Tarefas](014-yaml-backward-compatibility/tasks.md) | [Incompatibilidade](014-yaml-backward-compatibility/exec.md) |
| [Entradas inesperadas](015-fuzz-testing/spec.md) | [Plano](015-fuzz-testing/plan.md) | [Tarefas](015-fuzz-testing/tasks.md) | [Fuzzing](015-fuzz-testing/exec.md) |
| [Carga HTTP](016-load-testing/spec.md) | [Plano](016-load-testing/plan.md) | [Tarefas](016-load-testing/tasks.md) | [Carga](016-load-testing/exec.md) |
| [Cobertura de código](017-code-coverage/spec.md) | [Plano](017-code-coverage/plan.md) | [Tarefas](017-code-coverage/tasks.md) | [Cobertura](017-code-coverage/exec.md) |
| [Observabilidade](018-observability-testing/spec.md) | [Plano](018-observability-testing/plan.md) | [Tarefas](018-observability-testing/tasks.md) | [OpenTelemetry](018-observability-testing/exec.md) |
| [Mapas de contrato](020-contract-maps/spec.md) | [Plano](020-contract-maps/plan.md) | [Tarefas](020-contract-maps/tasks.md) | [Execução](020-contract-maps/exec.md) |
| [Expressões](021-expression-engine/spec.md) | [Plano](021-expression-engine/plan.md) | [Tarefas](021-expression-engine/tasks.md) | [Execução](021-expression-engine/exec.md) |
| [Validação de manifestos](022-manifest-validation/spec.md) | [Plano](022-manifest-validation/plan.md) | [Tarefas](022-manifest-validation/tasks.md) | [Execução](022-manifest-validation/exec.md) |
| [Autorização](023-auth-authorization/spec.md) | [Plano](023-auth-authorization/plan.md) | [Tarefas](023-auth-authorization/tasks.md) | [Execução](023-auth-authorization/exec.md) |
| [Proxy HTTP](024-http-proxy/spec.md) | [Plano](024-http-proxy/plan.md) | [Tarefas](024-http-proxy/tasks.md) | [Execução](024-http-proxy/exec.md) |
| [Propagação de erros](025-error-propagation/spec.md) | [Plano](025-error-propagation/plan.md) | [Tarefas](025-error-propagation/tasks.md) | [Execução](025-error-propagation/exec.md) |
| [Funções](026-action-functions/spec.md) | [Plano](026-action-functions/plan.md) | [Tarefas](026-action-functions/tasks.md) | [Execução](026-action-functions/exec.md) |
| [Operações DynamoDB](027-dynamodb/spec.md) | [Plano](027-dynamodb/plan.md) | [Tarefas](027-dynamodb/tasks.md) | [Execução](027-dynamodb/exec.md) |
| [Leitura de arquivos](028-file-reader/spec.md) | [Plano](028-file-reader/plan.md) | [Tarefas](028-file-reader/tasks.md) | [Execução](028-file-reader/exec.md) |
| [Ciclo de credenciais](029-token-lifecycle/spec.md) | [Plano](029-token-lifecycle/plan.md) | [Tarefas](029-token-lifecycle/tasks.md) | [Execução](029-token-lifecycle/exec.md) |
| [Carga de configuração](030-configuration-loading/spec.md) | [Plano](030-configuration-loading/plan.md) | [Tarefas](030-configuration-loading/tasks.md) | [Execução](030-configuration-loading/exec.md) |
| [Inicialização](031-startup/spec.md) | [Plano](031-startup/plan.md) | [Tarefas](031-startup/tasks.md) | [Execução](031-startup/exec.md) |
| [Idempotência avançada](032-idempotency/spec.md) | [Plano](032-idempotency/plan.md) | [Tarefas](032-idempotency/tasks.md) | [Execução](032-idempotency/exec.md) |
| [Isolamento entre consumidores](033-consumers/spec.md) | [Plano](033-consumers/plan.md) | [Tarefas](033-consumers/tasks.md) | [Execução](033-consumers/exec.md) |
| [Rotação de JWKS](034-rotation/spec.md) | [Plano](034-rotation/plan.md) | [Tarefas](034-rotation/tasks.md) | [Execução](034-rotation/exec.md) |
| [Cancelamento HTTP](035-cancel/spec.md) | [Plano](035-cancel/plan.md) | [Tarefas](035-cancel/tasks.md) | [Execução](035-cancel/exec.md) |
| [Recuperação de serviços](036-recovery/spec.md) | [Plano](036-recovery/plan.md) | [Tarefas](036-recovery/tasks.md) | [Execução](036-recovery/exec.md) |
| [Corpos grandes](037-payload/spec.md) | [Plano](037-payload/plan.md) | [Tarefas](037-payload/tasks.md) | [Execução](037-payload/exec.md) |
| [Precisão numérica](038-precision/spec.md) | [Plano](038-precision/plan.md) | [Tarefas](038-precision/tasks.md) | [Execução](038-precision/exec.md) |
| [Fusos horários](039-dates/spec.md) | [Plano](039-dates/plan.md) | [Tarefas](039-dates/tasks.md) | [Execução](039-dates/exec.md) |
| [Texto Unicode](040-unicode/spec.md) | [Plano](040-unicode/plan.md) | [Tarefas](040-unicode/tasks.md) | [Execução](040-unicode/exec.md) |
| [Recursos HTTP](041-resources/spec.md) | [Plano](041-resources/plan.md) | [Tarefas](041-resources/tasks.md) | [Execução](041-resources/exec.md) |
| [Encerramento do serviço](042-shutdown/spec.md) | [Plano](042-shutdown/plan.md) | [Tarefas](042-shutdown/tasks.md) | [Execução](042-shutdown/exec.md) |
| [Idempotência entre réplicas](043-replicas/spec.md) | [Plano](043-replicas/plan.md) | [Tarefas](043-replicas/tasks.md) | [Execução](043-replicas/exec.md) |
| [Primeiras chamadas concorrentes](044-cold-start/spec.md) | [Plano](044-cold-start/plan.md) | [Tarefas](044-cold-start/tasks.md) | [Execução](044-cold-start/exec.md) |
| [Resposta perdida](045-lost-response/spec.md) | [Plano](045-lost-response/plan.md) | [Tarefas](045-lost-response/tasks.md) | [Execução](045-lost-response/exec.md) |
| [Operações durante indisponibilidade](046-outage/spec.md) | [Plano](046-outage/plan.md) | [Tarefas](046-outage/tasks.md) | [Execução](046-outage/exec.md) |
| [Expiração do lock](047-lock-expiry/spec.md) | [Plano](047-lock-expiry/plan.md) | [Tarefas](047-lock-expiry/tasks.md) | [Execução](047-lock-expiry/exec.md) |
| [Fluxo extenso](048-long-flow/spec.md) | [Plano](048-long-flow/plan.md) | [Tarefas](048-long-flow/tasks.md) | [Execução](048-long-flow/exec.md) |
| [Cache entre versões](049-cache-upgrade/spec.md) | [Plano](049-cache-upgrade/plan.md) | [Tarefas](049-cache-upgrade/tasks.md) | [Execução](049-cache-upgrade/exec.md) |
| [Corpos grandes em paralelo](050-parallel-payload/spec.md) | [Plano](050-parallel-payload/plan.md) | [Tarefas](050-parallel-payload/tasks.md) | [Execução](050-parallel-payload/exec.md) |
| [Políticas combinadas](051-combined/spec.md) | [Plano](051-combined/plan.md) | [Tarefas](051-combined/tasks.md) | [Execução](051-combined/exec.md) |
| [Jornada de pedido](052-journey/spec.md) | [Plano](052-journey/plan.md) | [Tarefas](052-journey/tasks.md) | [Execução](052-journey/exec.md) |
| [Roadmap de estabilização](053-stabilization/spec.md) | [Plano](053-stabilization/plan.md) | [Tarefas](053-stabilization/tasks.md) | [Inventário](../KNOWN_ISSUES.md) |
| [Renovação do lock de idempotência](056-renew-idempotency-lock/spec.md) | [Plano](056-renew-idempotency-lock/plan.md) | [Tarefas](056-renew-idempotency-lock/tasks.md) | [Validação](056-renew-idempotency-lock/exec.md) |
| [Falhas HTTP](057-http-transport-errors/spec.md) | [Plano](057-http-transport-errors/plan.md) | [Tarefas](057-http-transport-errors/tasks.md) | [Validação](057-http-transport-errors/exec.md) |
| [Resultado desconhecido](058-unknown-result/spec.md) | [Plano](058-unknown-result/plan.md) | [Tarefas](058-unknown-result/tasks.md) | [Validação](058-unknown-result/exec.md) |
| [Contrato e Memory](059-storage-contract/spec.md) | [Plano](059-storage-contract/plan.md) | [Tarefas](059-storage-contract/tasks.md) | [Validação](059-storage-contract/exec.md) |
| [Disco local](060-storage-local/spec.md) | [Plano](060-storage-local/plan.md) | [Tarefas](060-storage-local/tasks.md) | [Validação](060-storage-local/exec.md) |
| [S3 compatível](061-storage-s3/spec.md) | [Plano](061-storage-s3/plan.md) | [Tarefas](061-storage-s3/tasks.md) | [Validação](061-storage-s3/exec.md) |
| [Conexões e validação](062-storage-settings/spec.md) | [Plano](062-storage-settings/plan.md) | [Tarefas](062-storage-settings/tasks.md) | [Validação](062-storage-settings/exec.md) |
| [Action objectStorage](063-storage-action/spec.md) | [Plano](063-storage-action/plan.md) | [Tarefas](063-storage-action/tasks.md) | [Validação](063-storage-action/exec.md) |
| [Integração e referência bilíngue](064-storage-docs/spec.md) | [Plano](064-storage-docs/plan.md) | [Tarefas](064-storage-docs/tasks.md) | [Validação](064-storage-docs/exec.md) |
