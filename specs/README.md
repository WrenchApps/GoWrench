# Regressão do GoWrench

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
