# Exemplos YAML

Escolha pelo resultado. Clique no arquivo para abrir o YAML completo ou no objetivo para ver o passo a passo dos exemplos locais.

## Teste em dois terminais

Com Docker e curl em Bash, salve `transform.yaml` da tabela abaixo na pasta atual. Inicie uma API por vez e use Ctrl+C para parar.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/app.yaml -v "${PWD}/transform.yaml:/app.yaml:ro" wrenchapps/wrench:latest
```

No segundo terminal, confira se o campo `internal` desapareceu.

```bash
curl -i http://127.0.0.1:9090/orders -H 'Content-Type: application/json' -d '{"code":"A1","internal":true}'
```

HTTP 200 · `{"id":"A1","reference":"A1"}`

## Locais · sem serviços externos

Troque apenas `transform.yaml` no comando Docker e use a rota da linha escolhida. Todos retornam HTTP 200 com as entradas indicadas.

Objetivo | Arquivo | Rota e corpo | Confira
---|---|---|---
[Responder com JSON](quick-start.md) | [hello.yaml](https://wrenchapps.github.io/GoWrench/examples/hello.yaml) | `GET /hello` | `{"message":"Hello, GoWrench!"}`
[Encadear duas actions](flow.md) | [flow.yaml](https://wrenchapps.github.io/GoWrench/examples/flow.yaml) | `GET /hello` | `X-Flow: complete`
[Escolher entrega por pedido](flow.md) | [decisions.yaml](https://wrenchapps.github.io/GoWrench/examples/decisions.yaml) | `POST /shipping · {"express":true}` | `express`
[Consultar preço e estoque em paralelo](flow.md) | [composition.yaml](https://wrenchapps.github.io/GoWrench/examples/composition.yaml) | `GET /offer` | `{"name":"CAFÉ","price":12.5,"units":7}`
[Remover um campo interno](maps.md) | [transform.yaml](https://wrenchapps.github.io/GoWrench/examples/transform.yaml) | `POST /orders · {"code":"A1","internal":true}` | `{"id":"A1","reference":"A1"}`
[Usar um nome padrão](maps.md) | [expressions.yaml](https://wrenchapps.github.io/GoWrench/examples/expressions.yaml) | `POST /profile · {"user":{}}` | `display = "guest"`
[Somar preços](maps.md) | [operations.yaml](https://wrenchapps.github.io/GoWrench/examples/operations.yaml) | `POST /summary · {"code":"a","items":[]}` | `total = 0`
[Validar pedidos](security-schemas.md) | [security-schemas.yaml](https://wrenchapps.github.io/GoWrench/examples/security-schemas.yaml) | `POST /orders · {"amount":1,"customer":{"email":"user@example.com"}}` | `{"accepted":true}`
[Exigir uma chave](security-gateway.md) | [security-gateway.yaml](https://wrenchapps.github.io/GoWrench/examples/security-gateway.yaml) | `GET /orders · X-API-Key: local-demo-key` | `ok`
[Restringir destinos](security-outbound.md) | [outbound-security.yaml](https://wrenchapps.github.io/GoWrench/examples/outbound-security.yaml) | `GET /catalog` | `{"items":[]}`
[Codificar em Base64](recipes.md) | [encode.yaml](https://wrenchapps.github.io/GoWrench/examples/encode.yaml) | `POST /encode · 42` | `aWQtNDI=`
[Limitar o corpo](recipes.md) | [http-limits.yaml](https://wrenchapps.github.io/GoWrench/examples/http-limits.yaml) | `POST /echo · ping` | `ping`

## Modelos que exigem preparação

A validação do manifesto não testa a conexão. Ajuste destinos e variáveis antes de iniciar. Use recursos descartáveis para testes de escrita.

Objetivo | Arquivo | Prepare primeiro
---|---|---
Encaminhar com header | [gateway.yaml](https://wrenchapps.github.io/GoWrench/examples/gateway.yaml) | API HTTP
Obter token de cliente | [outbound.yaml](https://wrenchapps.github.io/GoWrench/examples/outbound.yaml) | Servidor OAuth e API
Proteger rotas | [jwt.yaml](https://wrenchapps.github.io/GoWrench/examples/jwt.yaml) | JWKS e JWT
Validar assinatura de webhook | [hmac.yaml](https://wrenchapps.github.io/GoWrench/examples/hmac.yaml) | Chave de assinatura
Limitar chamadas e evitar repetições | [policies.yaml](https://wrenchapps.github.io/GoWrench/examples/policies.yaml) | Redis
Publicar eventos | [events.yaml](https://wrenchapps.github.io/GoWrench/examples/events.yaml) | Kafka, NATS, SNS
Criar item condicionalmente | [dynamodb.yaml](https://wrenchapps.github.io/GoWrench/examples/dynamodb.yaml) | DynamoDB Local e tabela
Gravar e listar arquivos | [storage.yaml](https://wrenchapps.github.io/GoWrench/examples/storage.yaml) | Diretório gravável
Usar um bucket | [storage-s3.yaml](https://wrenchapps.github.io/GoWrench/examples/storage-s3.yaml) | MinIO e credenciais
Calcular hash e assinar | [files.yaml](https://wrenchapps.github.io/GoWrench/examples/files.yaml) | Arquivos e chaves
Configurar TLS e telemetria | [production.yaml](https://wrenchapps.github.io/GoWrench/examples/production.yaml) | Certificados e serviços de destino
Encaminhar para dois serviços | [kubernetes.yaml](https://wrenchapps.github.io/GoWrench/examples/kubernetes.yaml) | Serviços internos do Kubernetes

## Exemplos da raiz do repositório

Escolha um arquivo por vez. Para começar, salve `configAppMath.yaml` na pasta atual e rode em Bash com Docker. A rota envia o resultado ao mock do próprio contêiner.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PORT=9090 -e PATH_FILE_CONFIG=/math.yaml -v "${PWD}/configAppMath.yaml:/math.yaml:ro" wrenchapps/wrench:latest
```

Em outro terminal, envie `4`. A sequência soma 2, subtrai 3, multiplica e divide por 3 e inverte o sinal.

```bash
curl -i http://localhost:9090/api/math -H 'Content-Type: application/json' -d '{"budget":{"value":4}}'
```

HTTP 200 · `{"budget":{"value":-3}}`

Se o mock ficar inacessível, confira se `PORT` é 9090 dentro do contêiner. Pare com Ctrl+C. Para testar outro arquivo, troque o nome antes de `:/math.yaml` e configure os recursos da tabela. Use ambientes descartáveis para ações de escrita. A validação automática dos arquivos não comprova a conexão com serviços externos.

Objetivo | Arquivo | Rota | Preparação
---|---|---|---
Calcular com `budget.value` | [configAppMath.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppMath.yaml) | `POST /api/math` | `PORT=9090`
Converter datas e listas | [configAppContractMaps.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppContractMaps.yaml) | `POST /api/map` | `PORT=9090`
Tratar uma resposta 400 simulada | [configAppFlowContractMap.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppFlowContractMap.yaml) | `POST /api/test` | `9090`
Transformar pagamento de arquivo | [configApp_map_flow.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configApp_map_flow.yaml) | `GET /api/json` | `PORT=9090, test.json`
Combinar rotas, headers e mocks | [configApp.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configApp.yaml) | `GET /api/customer` | `PORT=9090, SNS_TOPIC_ARN, test.json`
Encaminhar o ID da rota | [configAppParameterRequest.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppParameterRequest.yaml) | `GET /api/transactions/42` | `UPSTREAM_URL`
Encaminhar um prefixo | [configAppProxy.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppProxy.yaml) | `/jsons` | `UPSTREAM_URL`
Observar tags de requisição | [configAppTags.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppTags.yaml) | `POST /api/mock` | `OTLP localhost:4318`
Repetir o mesmo pedido | [configAppIdemp.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppIdemp.yaml) | `POST /api/mock` | `REDIS_CONNECTION`
Usar uma segunda configuração Redis | [configAppIdemp2.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppIdemp2.yaml) | `POST /api/mock2` | `REDIS_CONNECTION`
Limitar por minuto | [configAppRateLimit.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppRateLimit.yaml) | `POST /api/mock` | `Redis localhost:6379, partner-key`
Publicar por ID | [configAppKafka.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppKafka.yaml) | `POST /api/producer_message` | `Kafka localhost:29092`
Publicar em um stream | [configAppNats.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppNats.yaml) | `POST /api/push_message` | `NATS_SERVER_ADDRESS, JetStream`
Gravar um cadastro | [configAppDynamodb.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppDynamodb.yaml) | `POST /api/person` | `LocalStack :4566, test`
Assinar com chave RSA | [configAppSignature.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppSignature.yaml) | `POST /api/sign_test` | `PRIVATE_KEY_BASE64`
Enviar mensagem assinada | [configAppHash.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppHash.yaml) | `POST /api/hmac_test` | `HMAC_KEY, API_KEY, CLIENT_REQUEST_ID, CLIENT_CUSTOM_AUTH_*, CONSULT_PREPAYMENT_URL`
Usar certificado de cliente | [configAppTls.yaml](https://github.com/WrenchApps/GoWrench/blob/rc/1.2/configAppTls.yaml) | `/antares` | `DEMO_BASE_URL, DEMO_BASIC_AUTH, DEMO_*BASE64*`

Quando usar arquivos, monte um `test.json` fictício em `/test.json` no contêiner. Nas rotas adicionais de `configApp.yaml`, `/api/hellos` e `/api/hello/{id}` dependem de um servidor na porta 5250 e `/api/sns` publica no tópico configurado. Em `configAppTls.yaml` e `configAppHash.yaml`, substitua cada variável indicada entre chaves no ambiente de teste.
