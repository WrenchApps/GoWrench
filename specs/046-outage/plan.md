# Plano — Operações durante indisponibilidade

Parar Redis, NATS e Kafka, iniciar operações ainda sem os serviços e verificar status e entregas após retorno. Usar o script recovery.ps1 com sinalização entre Compose e a suíte Go no job Kafka.

## Constitution Check

Manter YAML, validação e contratos existentes (I–IV). Isolar processos e dados, limitar esperas, medir efeitos e reutilizar a suíte sem dependências novas (V–VIII).
