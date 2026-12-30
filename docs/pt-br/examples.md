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
