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
