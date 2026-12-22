# Feature Specification: Base de testes de caracterização

**Feature** `001-testing-foundation` · **Created** 2026-12-21 · **Status** Draft

Registrar o comportamento atual antes de mudar funcionalidades usadas por empresas.

## User Scenarios & Testing

### User Story 1 - Proteger os exemplos públicos (P1)

Como mantenedor, quero detectar se a API de exemplo mudou para avaliar o impacto antes de publicar.
Teste independente — executar os dois manifestos da documentação e comparar as respostas.

1. Dado o exemplo simples, quando consulto GET /hello, recebo 200 e a saudação JSON.
2. Dado o fluxo, a mesma chamada preserva a saudação e acrescenta X-Flow igual a complete.
3. Ao inverter a ordem das ações em memória, o último mock substitui os cabeçalhos.

### User Story 2 - Proteger os dados do fluxo (P2)

Como autor de um manifesto, quero detectar mudanças na seleção do corpo e nos valores alternativos.
Teste independente — preservar um resultado e consultar o corpo atual e o salvo separadamente.
Dado texto vazio, a alternativa para nulos mantém o vazio e a alternativa para nulos ou vazios usa o substituto.

### Edge Cases

Referências inexistentes devem ser detectadas. Rota desconhecida e método diferente devem manter 404 e 405 respectivamente.

## Requirements

### Functional Requirements

- FR-001 — Comparar status, tipo de mídia, cabeçalho de fluxo e conteúdo JSON dos exemplos.
- FR-002 — Verificar a seleção de corpos e a distinção entre ausência, texto vazio, zero e falso.
- FR-003 — Executar sem credenciais ou serviços de clientes e identificar o cenário de cada divergência.
- FR-004 — Manter os resultados esperados separados da resposta observada e exigir revisão para alterá-los.

### Key Entities

Manifesto, requisição, resposta de referência e corpo preservado por ID de ação.

## Success Criteria

### Measurable Outcomes

- SC-001 — Os dois exemplos passam em três execuções consecutivas com ordem variável.
- SC-002 — Uma alteração controlada de ordem produz uma diferença observável no cabeçalho.
- SC-003 — Nenhum arquivo de produção muda e nenhuma chamada é enviada a empresas.

### Extensão da cobertura de regressão

O [plano](plan.md) amplia a referência para os [contratos de integração](contracts/regression.md).
O mantenedor deve poder verificar encaminhamento HTTP, rejeições de acesso, transformações
e efeitos externos sem acessar ambientes de clientes. Cada cenário tem um resultado verificável
e a suíte externa pode ser executada separadamente.

## Assumptions

A referência é o estado local da RC incorporada à main, com os ajustes de manifesto já presentes.
As versões implantadas nos clientes ainda são desconhecidas. Redis e NATS usam instâncias descartáveis.
