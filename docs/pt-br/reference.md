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
| `actions[].runEvenIfFlowHasError` | Permite executar a action ap�s um erro no fluxo. Cache e acesso negado continuam bloqueando a execu��o. |

## httpRequestMock

Defina os campos abaixo em `actions[].http.mock`. Omita `http.request` nesse tipo de action.

| Campo | Uso |
| --- | --- |
| `contentType` | Se omitido, mant�m o tipo de m�dia atual. |
| `body` | Texto usado como corpo quando mirrorBody est� desativado. |
| `mirrorBody` | Use true para manter o corpo atual e ignorar body. |
| `statusCode` | Obrigat�rio em cada mock, inclusive com mirrorBody. Use 200 ou uma express�o que produza um c�digo HTTP v�lido, como `"{{wrenchContext.response.httpStatusCode}}"` para manter o status atual. |
| `headers` | Mapa de textos que substitui os cabeçalhos atuais da resposta. |

## Inicialização

| Variável | Efeito |
| --- | --- |
| `PORT` | Porta do servidor, padrão 9090. |
| `PATH_FILE_CONFIG` | Um caminho ou vários separados por vírgula. |
| `PATH_FOLDER_CONFIG` | Diretório lido recursivamente. Mantenha apenas manifestos nele. |

Escolha uma fonte de configuração. Com ambas as variáveis vazias, o processo busca `../../configApp.yaml` a partir do diretório de trabalho. No Docker, informe um caminho interno do contêiner.

Para injetar o nome do serviço, defina `service.name` como `"{{SERVICE_NAME}}"` e adicione `-e SERVICE_NAME=demo` antes do nome da imagem no comando Docker. A substituição ocorre antes da leitura do YAML pelo parser.
