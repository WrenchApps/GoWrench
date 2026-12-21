# YAML e ambiente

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
| `isProxy` | Quando ativo, omita method e aponte actionId para uma action httpRequest. |
| `actions[].id` | Identificador único usado pelo endpoint. |
| `actions[].type` | Use httpRequestMock para simular uma resposta. |

## httpRequestMock

Defina os campos abaixo em `actions[].http.mock`. Omita `http.request` nesse tipo de action.

| Campo | Uso |
| --- | --- |
| `contentType` | Tipo de mídia obrigatório, como application/json. |
| `body` | Texto obrigatório salvo quando mirrorBody é verdadeiro. Coloque o JSON entre aspas. |
| `mirrorBody` | Use true para manter o corpo atual e ignorar body. |
| `statusCode` | Código HTTP positivo substitui o atual, inicialmente 200. |
| `headers` | Mapa de textos que substitui os cabeçalhos atuais da resposta. |

## Inicialização

| Variável | Efeito |
| --- | --- |
| `PORT` | Porta do servidor, padrão 9090. |
| `PATH_FILE_CONFIG` | Um caminho ou vários separados por vírgula. |
| `PATH_FOLDER_CONFIG` | Diretório lido recursivamente. Mantenha apenas manifestos nele. |

Escolha uma fonte de configuração. Com ambas as variáveis vazias, o processo busca `../../configApp.yaml` a partir do diretório de trabalho. No Docker, informe um caminho interno do contêiner.

Para injetar o nome do serviço, defina `service.name` como `"{{SERVICE_NAME}}"` e adicione `-e SERVICE_NAME=demo` antes do nome da imagem no comando Docker. A substituição ocorre antes da leitura do YAML pelo parser.
