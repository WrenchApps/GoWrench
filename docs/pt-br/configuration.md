# Como montar o YAML

Comece pelo [manifesto mínimo](quick-start.md). Para mudar a URL pública, edite `route`. Para mudar o comportamento, mantenha a rota e troque a action referenciada. Os IDs precisam coincidir exatamente.

## Campos de uma rota

Campo | Tipo | Uso e padrão
---|---|---
`service.name`, `service.version` | string | Identifique o serviço e a versão. Declare o serviço uma só vez.
`api.endpoints[].route` | string | Informe o caminho, por exemplo `/orders/{id}`.
`method` | string | Use `get`, `post`, `put`, `patch` ou `delete`. Omita o campo em rotas com `isProxy: true`.
`actionId` | string | Uma operação. Deve existir em `actions[].id`.
`flowActionId` | string[] | Alternativa a `actionId`. Lista ordenada de IDs.
`flow` | lista | Lista de passos com decisões e grupos paralelos. Veja [fluxos e decisões](flow.md). Use no lugar de `actionId` ou `flowActionId`.
| `responseSchemaId` | ID do [schema de resposta](security-schemas.md) opcional. |
| `projectResponse` | Remove campos extras antes de validar. Exige `responseSchemaId`. Padrão `false`. |
`enableAnonymous` | bool | Padrão false. Se true, ignora autorização da API nesta rota.
`idempId`, `rateLimitId` | string | Opcionais. Referenciam `idemps` e `rateLimits`.
`isProxy`, `streamResponse` | bool | Ambos começam desativados. Veja as restrições de streaming na referência.

## Como os blocos se conectam

Bloco | Relação
---|---
`actions` | Cada `id` identifica um `type` e seu bloco. Consulte o [catálogo](actions.md).
`contract.maps` | `trigger.before.contractMapId` / `trigger.after.contractMapId` → `contract.maps[].id`
`connections.storage[]` | `objectStorage.connectionId` → [Local, S3, Memory](storage.md)
`connections` | `redisConnectionId` → Redis, `connectionId` → Kafka/NATS, `tableId` → tabela DynamoDB.
`tokenCredentials` | `http.request.tokenCredentialId` → `tokenCredentials[].id`
`keys` | `func.sign.keyId` → `keys[].id`
`tls` | `http.request.tlsId` / `tokenCredentials[].tlsId` → `tls[].id`

## Arquivos e ambiente

**Executando o binário diretamente?** A inicialização lê `.ENV` e depois `.ENV.<APP_ENV>` no diretório de trabalho. Esses arquivos podem sobrescrever variáveis do processo, inclusive `PATH_FILE_CONFIG`. Para isolar a execução, aponte `PATH_FOLDER_ENV_FILES` para uma pasta vazia com barra no final ou siga [o guia Docker](quick-start.md). A imagem final não inclui os arquivos de ambiente do repositório.

Para separar o projeto, mova `actions` para `actions.yaml` e mantenha `service` e `api` em `api.yaml`. Monte os dois arquivos no contêiner e use `PATH_FILE_CONFIG=/config/api.yaml,/config/actions.yaml`. Outra opção é `PATH_FOLDER_CONFIG=/config`. Escolha só uma delas e não dependa da ordem de leitura para sobrescrever IDs.

Use `name: "{{SERVICE_NAME}}"` com `SERVICE_NAME=orders` no processo. A interpolação ocorre antes da leitura do YAML. Já `{{bodyContext.id}}` é avaliada durante a requisição.

[Todos os campos](fields.md) · [Limites, padrões e validações](reference.md)
