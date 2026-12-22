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
