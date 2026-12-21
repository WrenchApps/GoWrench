<!-- Sync Impact Report
Versão 1.0.0 → 1.1.0 (MINOR).
Adicionado o princípio VIII. Simplicidade em primeiro lugar.
Princípios I–VII preservados. Nenhuma outra seção adicionada ou removida.
Nenhuma pendência.
-->

# GoWrench Constitution

## Core Principles

### I. YAML declarativo

O GoWrench permite compor APIs e serviços sem escrever código específico para cada rota.
Antes de criar uma opção, verifique se actions, expressões e mapas de contrato existentes
resolvem o caso. Toda nova capacidade configurável deve ter uma representação YAML
documentada com um exemplo mínimo e valores fictícios. A implementação Go deve ser
reutilizável entre endpoints.

### II. Compatibilidade dos contratos

Manifests válidos devem manter o comportamento anterior quando uma opção nova é omitida.
Preserve a grafia das chaves, os valores padrão, a ordem das ações e os resultados HTTP
observáveis. Uma quebra intencional deve identificar os consumidores afetados, explicar
a necessidade e mostrar como migrar a configuração antes da entrega.

### III. Composição de actions e handlers

Uma nova action deve integrar o tipo declarado, a validação e a montagem da cadeia.
Deve funcionar tanto em `actionId` quanto em `flowActionId` quando aplicável. Preserve os
mapeamentos antes e depois de cada ação. Transformações devem usar `BodyContext` para
respeitar `body.use` e `body.preserveCurrentBody`. Guardar um resultado pelo ID da ação
deve deixar o corpo corrente disponível para a próxima etapa.

### IV. Validação na inicialização

Valide campos obrigatórios e combinações de opções no bloco responsável. Após combinar
os arquivos, valide referências entre blocos e IDs duplicados no escopo correspondente.
Uma configuração inválida detectável na carga deve produzir um erro que identifique o
campo e, quando disponível, o ID afetado antes de servir requisições. A combinação de
arquivos deve produzir resultados independentes da ordem de iteração de mapas Go.

### V. Concorrência e uso de memória

Handlers da cadeia são compartilhados. Dados de uma requisição devem permanecer em seus
contextos. Qualquer estado mutável compartilhado deve ter uma estratégia explícita de
sincronização. Evite copiar corpos completos ou recriar clientes a cada etapa sem
necessidade demonstrada. Ao alegar ganho de desempenho, compare a mesma carga antes e
depois e registre a métrica relevante, como alocações por operação ou latência.

### VI. Observabilidade e proteção de dados

Preserve a propagação de contexto e encerre cada span criado. Métricas e traces devem
refletir a resposta efetiva, inclusive em recusas de acesso e retornos de cache.
Use a rota configurada para agrupar métricas. Credenciais, tokens e segredos devem ficar
fora de logs, atributos de spans, exemplos e dados de teste versionados.

### VII. Testes de comportamento

Toda alteração de comportamento deve incluir teste Go executável que demonstre o
resultado esperado. Para correções, reproduza a regressão. Para extensões de contrato,
cubra a configuração anterior, a nova e uma entrada inválida pertinente. Use serviços
locais de teste ou substitutos controlados para verificar efeitos externos sem depender
de credenciais reais.

### VIII. Simplicidade em primeiro lugar

Em toda decisão de projeto, escolha a solução mais simples que atenda aos requisitos
atuais e respeite os demais princípios. Considere tanto a facilidade de configurar o
YAML quanto a de entender, testar e manter o código Go.

Antes de introduzir uma abstração, dependência ou opção de configuração, identifique
o problema concreto que ela resolve e explique por que a alternativa mais simples
é insuficiente. Adie generalizações que só atendam a necessidades hipotéticas.

## Contratos de execução

A ordem de referência da cadeia HTTP é preparação, autorização, limite de requisições,
idempotência, actions e resposta final. As etapas opcionais dependem do manifesto.
Mudanças nessa ordem exigem análise dos efeitos sobre acesso, cache e chamadas externas.

Uma recusa ou um resultado em cache deve impedir a repetição dos efeitos da action e
preservar a finalização da resposta. Ao alterar esse caminho, verifique status, headers,
corpo e número de chamadas externas. Diferencie falha de autenticação (401) de acesso
negado a uma identidade autenticada (403).

## Fluxo de desenvolvimento

- A especificação deve descrever o comportamento observável e os cenários de aceitação.
  Para mudanças públicas, inclua a configuração de entrada e o resultado esperado.
- No `Constitution Check` do plano, identifique os princípios afetados e como verificá-los.
  Reavalie o plano após o desenho técnico. Registre desvios e alternativas consideradas.
- Inclua nas tarefas os testes exigidos pelo princípio VII, mesmo quando o modelo
  genérico os marcar como opcionais.
- Para mudanças Go, aplique `gofmt` aos arquivos tocados e execute `go test -v ./...` na raiz.
  Confira se os testes relevantes executaram. Para mudanças em estado compartilhado,
  rode também `go test -race` nos pacotes afetados quando o ambiente permitir.
  Relate falhas e verificações que ficaram sem execução.

## Governance

Esta constituição orienta as decisões do projeto e prevalece sobre orientações genéricas
dos modelos do Spec Kit. Consulte `AGENTS.md` e as skills do GoWrench para localizar
as convenções de implementação. A revisão de cada mudança deve verificar os princípios
aplicáveis e as evidências apresentadas. Uma exceção deve registrar motivo, escopo,
risco e mitigação na revisão, sem alterar a regra para trabalhos futuros.

Para emendar este documento, descreva a motivação, identifique as regras afetadas,
avalie a migração necessária e submeta a mudança à revisão dos mantenedores. Atualize
a versão e a data de emenda, preservando a ratificação original. Use MAJOR para remover
ou redefinir regras de modo incompatível, MINOR para novos princípios ou ampliações
substanciais e PATCH para esclarecimentos sem mudança de obrigação.

**Version**: 1.1.0 | **Ratified**: 2026-12-21 | **Last Amended**: 2026-12-21
