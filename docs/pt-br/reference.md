# YAML e ambiente

## 1.2 em homologação

Confira [políticas do gateway](security-gateway.md), [schemas](security-schemas.md), [saída HTTP](security-outbound.md) e [identidade](security-identity.md). Antes da atualização, alinhe o algoritmo JWT ao emissor e revise scopes completos. Tokens antes aceitos por outro algoritmo ou escopo parcial serão recusados. Ao habilitar mTLS, adapte as sondas do Helm, inclusive /hc. Políticas e schemas são opcionais.


Esta referência cobre endpoints HTTP e respostas simuladas. Veja o [exemplo completo](quick-start.md).

## Serviço e roteamento

| Campo | Uso |
| --- | --- |
| `service.name` | Nome do serviço. Obrigatório. |
| `service.version` | Versão do serviço em texto. Obrigatória. |
| `api.endpoints[].route` | Use caminho em minúsculas iniciado por /, pois a aplicação converte a URL recebida para minúsculas. |
| `method` | Em rotas comuns, use get, post, put, patch ou delete. |
| `actionId` | ID de uma única action. |
| `flowActionId` | Lista ordenada de IDs em lugar de actionId. |
| `flow` | Lista de passos com decisões e grupos paralelos. Veja [fluxos e decisões](flow.md). Use no lugar de `actionId` ou `flowActionId`. |
`responseSchemaId` | string | ID do [schema de resposta](security-schemas.md) opcional.
`projectResponse` | boolean | Remove campos extras antes de validar. Exige `responseSchemaId`. Padrão `false`.
| `isProxy` | Quando ativo, omita method e aponte actionId para uma action httpRequest. |
| `actions[].id` | Identificador único usado pelo endpoint. |
| `actions[].type` | Use httpRequestMock para simular uma resposta. |
| `actions[].runEvenIfFlowHasError` | Permite recuperar um erro de uma action. Cache, acesso negado e recusa pelo limitador do GoWrench continuam bloqueando a execução. |

Quando a cota da rota se esgota, o GoWrench retorna HTTP 429 com `Retry-After` em segundos e o corpo `rate limit exceeded` em texto simples. A recusa acontece antes da consulta de idempotência, tanto em `actionId` quanto em `flowActionId`. Um erro HTTP do destino ainda pode acionar a recuperação.

## httpRequestMock

Defina os campos abaixo em `actions[].http.mock`. Omita `http.request` nesse tipo de action.

| Campo | Uso |
| --- | --- |
| `contentType` | Se omitido, mantém o tipo de mídia atual. |
| `body` | Texto usado como corpo quando mirrorBody está desativado. |
| `mirrorBody` | Use true para manter o corpo atual e ignorar body. |
| `statusCode` | Obrigatório salvo com `mirrorBody: true`. Quando omitido, mantém o status atual (inicialmente 200). Número ou expressão explícita tem precedência. |
| `headers` | Mapa de textos que substitui os cabeçalhos atuais da resposta. |

## Inicialização

| Variável | Efeito |
| --- | --- |
| `PORT` | Porta do servidor, padrão 9090. |
| `PATH_FILE_CONFIG` | Um caminho ou vários separados por vírgula. |
| `PATH_FOLDER_CONFIG` | Diretório lido recursivamente. Mantenha apenas manifestos nele. |

Escolha uma fonte de configuração. Com ambas as variáveis vazias, o processo busca `../../configApp.yaml` a partir do diretório de trabalho. No Docker, informe um caminho interno do contêiner.

Para injetar o nome do serviço, defina `service.name` como `"{{SERVICE_NAME}}"` e adicione `-e SERVICE_NAME=demo` antes do nome da imagem no comando Docker. A substituição ocorre antes da leitura do YAML pelo parser.

## Idempotência em operações longas

Em `idemps`, `ttlInSeconds` controla por quanto tempo o Redis guarda a resposta após o processamento.
Por exemplo, `ttlInSeconds: 300` mantém a resposta por cinco minutos. Não é necessário mudar o YAML.

O lock de processamento dura 20 segundos e é renovado a cada terço desse prazo enquanto a
ação está em andamento. Se outra chamada usar a mesma chave, ela recebe a resposta em cache
quando disponível ou HTTP 409 se esgotar as tentativas enquanto o lock estiver ocupado.

Se a renovação falhar, a ação em andamento pode concluir e a resposta não é salva. Uma réplica
que perdeu o lock não sobrescreve uma resposta já gravada. No Redis Cluster, a confirmação
de propriedade e a gravação condicional são comandos separados para preservar chaves em slots
distintos. Para operações irreversíveis, valide a identidade do pedido também no destino.
Uma queda do Redis ou a perda de uma resposta pode permitir nova execução.

### Perda da resposta do destino

Para um endpoint com `idempId: orders` e uma conexão Redis chamada `cache`, use um identificador único e estável por pedido.

```yaml
idemps:
  - id: orders
    redisConnectionId: cache
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 300
    unknownResultTtlInSeconds: 60
```

Se a transmissão já começou e a resposta se perde, a primeira chamada recebe 502. Quando o Redis grava o conflito, novas tentativas na mesma rota com a mesma chave recebem 409 (`Upstream result unknown`) por 60 segundos sem chamar o destino. Uma resposta 503 completa permite nova tentativa imediata. Omitir a opção ou usar zero mantém apenas o tempo restante do lock. Valores negativos são inválidos. Uma janela curta pode expirar antes do lock original.

Se o destino aceita deduplicação, adicione este mapeamento em `http.request` na action.

```yaml
headers:
  Idempotency-Key: "{{wrenchContext.request.headers.X-Order}}"
```

Consulte o pedido no destino antes de repetir. A expiração, a perda de posse do lock ou uma falha no Redis podem permitir efeitos duplicados.

### Idempotência por empresa

Em uma rota autenticada por JWKS com `idempId: orders` e conexão Redis `cache`, use uma claim textual que identifique a empresa.

```yaml
idemps:
  - id: orders
    redisConnectionId: cache
    scope: "{{wrenchContext.request.token.claims.tenant}}"
    key: "{{wrenchContext.request.headers.X-Order}}"
    ttlInSeconds: 300
```

O GoWrench separa locks, respostas e conflitos temporários por serviço, rota, método, empresa e chave. Duas empresas podem enviar o mesmo número de pedido. Só a repetição na mesma empresa reutiliza a resposta. Use um escopo mais específico se a resposta for privada de um usuário.

A opção `scope` exige uma expressão de claim ou de cabeçalho. Claims exigem JWKS e rotas sem acesso anônimo. Como alternativa, `scope: "{{wrenchContext.request.headers.X-Tenant}}"` só é seguro se um gateway confiável autenticar a empresa, sobrescrever o cabeçalho e impedir acesso direto. A opção não autentica o cliente.

Com `scope`, os dois valores devem ser textos não vazios. Valores ausentes, em branco ou cabeçalhos simples repetidos retornam 400 sem executar a action, inclusive com `runEvenIfFlowHasError`. Falhas de autorização anteriores mantêm 401 ou 403.

Sem `scope`, o comportamento anterior permanece, inclusive o risco de compartilhar respostas com chaves iguais ou ausentes. A ativação usa novas chaves Redis. Atualize todas as réplicas antes de ativar, drene requisições e reconcilie pedidos pendentes antes da troca ou reversão. Mantenha o mesmo isolamento no destino.

## Rotação de chaves JWKS

Inclua a autorização no bloco `api` existente. Substitua a URL de exemplo pelo endereço do emissor.

```yaml
api:
  authorization:
    type: jwks
    jwksUrl: "https://issuer.example.invalid/keys"
    algorithm: RS256
    jwksRefreshIntervalInSeconds: 300
```

Cada processo mantém um cache por URL. Omitir o intervalo ou usar zero seleciona 300 segundos. Valores negativos são inválidos. Um intervalo positivo exige `type: jwks`.

- A primeira requisição que precisa validar uma assinatura após o prazo busca as chaves. Sem tráfego, não há consulta periódica.
- Um `kid` desconhecido pode antecipar a consulta. Requisições simultâneas compartilham a atualização. Depois dessa consulta ou de uma falha, novas tentativas por chave desconhecida aguardam até 10 segundos, ou o intervalo configurado se for menor.
- Uma atualização bem-sucedida substitui o conjunto inteiro. Durante a sobreposição, as duas chaves podem validar tokens. Uma chave retirada pode continuar válida até a próxima atualização. Trocar o material mantendo o mesmo `kid` não antecipa a consulta.
- Cada consulta tem prazo de 5 segundos. Se o emissor estiver indisponível, chaves conhecidas continuam utilizáveis somente até o vencimento do cache. Sem chave válida, a rota protegida responde 401. Uma nova requisição após o intervalo de tentativa pode recuperar o serviço sem reiniciar.

Para uma troca planejada, publique a nova chave com outro `kid` antes de começar a emitir tokens com ela. Mantenha a anterior publicada enquanto os tokens antigos precisarem ser aceitos.

## DynamoDB

Use `type: dynamodb` e referencie pelo `tableId` uma tabela já configurada em `connections.dynamodb.tables`. Neste exemplo, `events` tem chave de partição `owner` e chave de ordenação `date`, ambas de texto. Proteja a rota de consulta com JWKS e uma claim `tenant`.

```yaml
actions:
  - id: createEvent
    type: dynamodb
    dynamodb: {tableId: events, command: create}
  - id: listEvents
    type: dynamodb
    dynamodb:
      tableId: events
      command: list
      key:
        partitionKeyValue: "{{wrenchContext.request.token.claims.tenant}}"
```

Para gravar, envie um objeto JSON como `{"owner":"A","date":"2026-01-02","state":"new"}`. A aplicação deve autorizar a operação e vincular o proprietário à identidade verificada antes de gravar. A chave da action de listagem não restringe a escrita.

| Comando | Comportamento |
|---|---|
| `create` | Cria e retorna o documento com 201. Chave completa já existente retorna 409. |
| `update` | Substitui todo o documento e retorna 200. Item ausente retorna 404. |
| `createOrUpdate` | Cria ou substitui todo o documento e retorna 200. |
| `get` | Leitura consistente por chave completa. Retorna o documento com 200 ou 404 se ausente. |
| `delete` | Remove por chave completa. Retorna `{}` com 200 ou 404 se ausente. |
| `list` | Retorna uma página com 200 e leitura eventualmente consistente. |

As escritas usam o corpo selecionado por `body.use` ou o corpo atual. Inclua todas as chaves da tabela. Campos omitidos na substituição são removidos. Em `get` e `delete`, defina `key.partitionKeyValue` e, para chave composta, `key.sortKeyValue`. Entrada ou chave inválida retorna 400.

### Listagem

Com `key.partitionKeyValue`, a action usa Query e restringe os resultados a essa partição. Um valor ausente retorna 400. Não configure `sortKeyValue` para listar.

**Sem `key`, `list` usa Scan e pode devolver dados de todas as empresas.** Revise a autorização e as permissões antes de habilitar rotas existentes que antes retornavam 500.

Envie `{}` ou o corpo vazio para uma página de até 100 itens. Para limitar a página, envie `{"limit":1}`. Valores aceitos de 1 a 100. A resposta usa `{"items":[{"owner":"A","date":"01"}],"nextKey":{"owner":"A","date":"01"}}`. Copie `nextKey` inteiro para `startKey` no corpo seguinte, por exemplo `{"limit":1,"startKey":{"owner":"A","date":"01"}}`. Pare quando `nextKey` não estiver presente. A listagem sem itens retorna `{"items":[]}`. Use chaves de texto ou numéricas.

## Encerramento gracioso

SIGTERM e SIGINT interrompem novas conexões e aguardam as requisições ativas. O prazo padrão é de 30 segundos. Configure `SHUTDOWN_TIMEOUT_SECONDS` com um inteiro positivo. Depois do prazo as conexões restantes são fechadas. Configure o orquestrador com prazo maior para permitir a finalização.

## Cancelamento HTTP

O cancelamento do cliente interrompe a chamada HTTP em andamento no proxy e na action `httpRequest`. O contexto da cadeia continua disponível para finalizar a idempotência. Cancelar a conexão não desfaz operações já executadas no destino.

## Health check

O `/hc` volta a responder 200 na primeira consulta após a remoção do último erro. Consulta o manifesto e os erros registrados de conexões, chaves e credenciais a cada pedido. A renovação publica os erros a cada ciclo (intervalo de dois minutos). A sonda não tenta reconectar serviços.

## Precisão de math

Mapas com `math` preservam inteiros grandes e calculam frações exatas até o fim da etapa. Por exemplo, `0.1 * 3` resulta em `0.3`. Só resultados periódicos são arredondados para 16 casas decimais. Cada operando aceita até 4096 caracteres e até três dígitos no expoente. Divisão por zero ou operando inválido resulta em HTTP 500.

## Datas com fuso

`format.date` e `parse.toDate` convertem datas RFC3339 com fuso para UTC. Por exemplo, `2024-03-01T00:15:00+02:00` vira `29/02/2024` com `dd/MM/yyyy`. Valores sem fuso continuam aceitando os formatos anteriores.

## Limites HTTP

[Exemplo completo](../examples/http-limits.yaml). Todas as opções de `service.http` são opcionais. Omitir o bloco preserva o comportamento anterior. Use durações positivas como `500ms` ou `15s` e tamanhos inteiros positivos em bytes ou com `B`, `KB`, `MB`, `GB`, `KiB`, `MiB` ou `GiB`. MB equivale a 1.000.000 bytes. Valores inválidos impedem a inicialização.

| Opção | Alcance |
| --- | --- |
| `readHeaderTimeout` | Leitura dos headers. Herda `readTimeout` por padrão. |
| `readTimeout` | Leitura do pedido completo, incluindo o corpo. |
| `writeTimeout` | Prazo de escrita do servidor. Reserve tempo para todas as actions. |
| `idleTimeout` | Espera pelo próximo pedido na conexão persistente. Herda `readTimeout` por padrão. |
| `requestTimeout` | Prazo por chamada HTTP externa, incluindo a leitura da resposta. A expiração no proxy ou na action HTTP resulta em 504. |
| `maxRequestBodySize` | Rejeita pedidos maiores com 413 antes das actions. Outras falhas de leitura do corpo retornam 500. |
| `maxResponseBodySize` | Resposta HTTP externa maior resulta em 502. O conteúdo parcial é descartado. |

Cada rota pode substituir um ou ambos os tamanhos em `api.endpoints[].http`. Os demais campos são herdados do serviço. O tamanho exato é aceito. Os limites globais de saída também valem para chamadas de credenciais de token. O teto de resposta incide na leitura externa e não restringe corpos gerados ou transformados. Prazos do servidor podem fechar a conexão sem resposta HTTP de erro.

## Segurança HTTP e migração

A partir da revisão GW-21, a compilação requer Go 1.26 ou superior. Imagens de build e scripts Docker já incluem a mudança. Quem usa o binário pronto não precisa instalar Go.

```yaml
service:
  name: example
  version: "1"
  requireTLSVerification: true
  otel:
    enable: true
    collectorUrl: https://otel.example.org:4318
    traceTags:
      environment: staging
```

- `service.requireTLSVerification: true` rejeita `insecure: true` em `http.request` e `tokenCredentials` antes de iniciar o servidor. Essa política também exige uma origem HTTPS explícita quando o coletor OTLP está ativo. Sem essa política, a exceção explícita continua disponível com aviso. A verificação de certificados continua ligada por padrão. Essa opção não transforma HTTP em HTTPS. Use URLs HTTPS e configure `caBase64` para autoridades privadas. Um perfil TLS inválido não fica disponível.
- `collectorUrl` aceita uma origem HTTP ou HTTPS sem credenciais, caminho ou query. O formato antigo `host:porta` continua usando HTTP com aviso. O exportador acrescenta `/v1/traces`, `/v1/metrics` ou `/v1/logs`.
- `http.url` passa a conter só a origem. O cliente omite corpos de erro nos logs e traces mesmo com `hideBodyLogs: false`. A resposta da aplicação continua intacta. Chaves de Kafka, idempotência e rate limit deixam de ser atributos dos spans. Revise dashboards que usavam esses campos.
- `traceTags` omite objetos, listas, referências diretas a headers e URI e padrões sensíveis como token, senha em campos `password` e cookies. O filtro não reconhece todos os dados pessoais ou segredos em campos arbitrários. Configure apenas valores públicos.
- `GET /hc` usa `Cache-Control: no-store`. Em falhas, retorna HTTP 500 e categorias em vez de mensagens internas, por exemplo `{"status":"unhealthy","errors":["connections","tls"]}`. Outras categorias são `configuration`, `credentials` e `keys`. Monitore o status HTTP e evite depender do texto anterior. Erros de carga TLS agora também afetam a saúde.

## Streaming de resposta no proxy

Use `streamResponse: true` para começar a entregar a resposta enquanto o destino envia dados. A entrada é lida e validada por inteiro antes da chamada. Para voltar à leitura integral da resposta, remova a opção ou use `false`.

```yaml
service:
  name: download
  version: "1"
  http:
    maxRequestBodySize: 1MiB
    requestTimeout: 2m
api:
  endpoints:
    - route: /files
      isProxy: true
      streamResponse: true
      actionId: fetch
actions:
  - id: fetch
    type: httpRequest
    http:
      request:
        url: https://files.example.org
      response:
        mapResponseHeaders: [Content-Type]
```

- Requer `isProxy: true` e uma única action `httpRequest` via `actionId`. A carga rejeita `flowActionId`, `idempId`, `trigger`, `body`, `traceTags` ou `maxResponseBodySize` global ou local nessa combinação. Use a resposta padrão para aplicar um limite de saída.
- Configure os headers de resposta como nas outras rotas. `requestTimeout` inclui a leitura do fluxo. Ajuste também `writeTimeout` se configurado. Se o destino falhar após o envio dos headers, o servidor interrompe a resposta. O consumidor deve tratar uma leitura incompleta como falha, mesmo com status 200.
- Clientes HTTP compartilham até 100 conexões ociosas por perfil TLS, até 16 por host, por 90 segundos. Estes parâmetros não limitam requisições ativas.

## Resiliência e circuit breaker HTTP

```yaml
service:
  name: orders
  version: "1"
  http:
    requestTimeout: 5s
api:
  endpoints:
    - {route: /orders, method: get, actionId: list}
actions:
  - id: list
    type: httpRequest
    http:
      request:
        method: get
        url: https://orders.example.org/orders
        circuitBreaker:
          enabled: true
          failureThreshold: 5
          openTimeout: 30s
          halfOpenRequests: 2
```

O circuito fica desativado sem `enabled: true`. Os três valores do exemplo são os padrões e devem ser positivos. O estado pertence à action no processo. Rotas que usam a mesma action compartilham esse estado, inclusive para URLs calculadas. Actions diferentes e réplicas independentes têm circuitos próprios. Reiniciar o processo zera o estado.

1. **Fechado.** Cinco falhas consecutivas abrem o circuito. Contam erros de transporte, prazo externo excedido, erro de leitura e respostas 5xx. Um 4xx sinaliza disponibilidade e zera a sequência. Cancelar o pedido do cliente não altera a contagem.
2. **Aberto.** Sem chamar o destino, a action devolve `503 Service Unavailable`. O GoWrench não repete automaticamente o pedido. Uma action de recuperação configurada pode produzir outra resposta final.
3. **Em teste.** Depois de 30 segundos, os próximos dois pedidos reais testam o destino. Os demais recebem 503 até a conclusão. Dois sucessos fecham o circuito. Uma falha reinicia o intervalo. Cancelamento libera a vaga. Em streaming, a sonda dura até o fim da transferência. Falhas após o envio dos headers não podem substituir o status entregue.

Para desativar, remova `circuitBreaker` ou use `enabled: false`. Configure `requestTimeout` para evitar esperas indefinidas por uma sonda.

### Mensageria e encerramento

SNS e Kafka recebem o prazo e o cancelamento do cliente. A mensagem pode já ter sido entregue quando a chamada é cancelada. Evite repetir publicações sem deduplicação. Os sucessos continuam com HTTP 202 (SNS), 200 (Kafka) e 204 (NATS sem preservação). Falhas de publicação usam 500 e mensagens estáveis `SNS publish failed`, `Kafka publish failed` ou `NATS publish failed`, sem o erro bruto do SDK. Com preservação do corpo em Kafka e NATS, a mensagem fica no resultado da action. NATS também sinaliza falha nesse modo.

SIGTERM e SIGINT interrompem a renovação de credenciais. O servidor drena pedidos ativos antes de liberar conexões e finalizar a telemetria. Todas as etapas compartilham `SHUTDOWN_TIMEOUT_SECONDS` (30 s por padrão). Ao expirar, a finalização pode ficar incompleta.

## Ciclo de vida das conexões

Na inicialização sequencial, substituir um cliente Redis ou NATS com o mesmo ID fecha o cliente anterior após a nova conexão ter sucesso. O JetStream passa a usar a nova conexão. Se a tentativa falhar, o cliente anterior continua disponível. A recarga de configuração durante o atendimento de requisições permanece fora do escopo.

## Medição de desempenho

Para medir alternativas de expressões, escrita em mapas e consulta concorrente ao cache de writers Kafka, rode `go test -run "^$" -bench "Fallback|MapWrites|WriterLookup" -benchmem -benchtime=350ms -cpu=4 -count=5 ./tests/integration ./app/startup/connections`. O teste Kafka mede apenas a consulta em memória, sem publicar mensagens. Compare as medianas no mesmo ambiente.

## Qualidade contínua

Em PRs, pushes na main e segundas às 04h17 UTC, `test` roda a suíte Go, govulncheck e Staticcheck. `local` roda `go test -race -shuffle=on -count=3 ./...` e fuzz. As integrações externas ficam na matriz Docker. Qualquer diagnóstico de `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 "-checks=inherit,SA9003" ./...` reprova o CI.

DynamoDB e NATS verificam o cancelamento antes de iniciar a operação. O prazo do cliente limita chamadas ao DynamoDB e a espera pela confirmação do JetStream (até cinco segundos). Cancelar não desfaz uma mensagem ou escrita já aceita. O registro de idempotência continua independente da conexão HTTP.

O resumo de `benchmarks` compara cinco amostras por revisão no mesmo runner. A base é o alvo do PR, o SHA anterior do push ou o primeiro pai em execuções agendadas e manuais. Um aumento superior a 10% na mediana de ns/op, B/op ou allocs/op gera aviso. Confira os dados brutos no artefato (até 90 dias) e repita a medição antes de concluir que houve regressão.

O soak semanal usa cinco usuários por 30 minutos. Para repetir, marque `soak` em Run workflow de Regression ou rode `./tests/load/run.ps1 soak -SoakDuration 30m`. Sem o parâmetro, o teste local dura cinco minutos.
