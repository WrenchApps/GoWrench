# Solução de problemas

## O manifesto não abre

Execute o Docker na raiz do repositório. Confira se o arquivo existe na máquina e se o destino da montagem em `-v` coincide com `PATH_FILE_CONFIG`. Ao carregar um arquivo, deixe `PATH_FOLDER_CONFIG` sem valor.

## Conexão recusada ou porta ocupada

Confira os logs do contêiner. Se a porta 9090 estiver ocupada, use o mapeamento `127.0.0.1:9091:9090` e acesse `http://127.0.0.1:9091/hello`. O contêiner continua escutando na porta 9090.

## 404 ou 405

Confira a rota para o erro 404 e o método para o 405. O tutorial usa `GET /hello`. O caminho raiz serve uma página de diagnóstico separada.

## Corpo inesperado ou cabeçalho ausente

Reinicie após editar o manifesto. Confira a grafia dos IDs e use apenas um dos campos `actionId` e `flowActionId`. No [exemplo de fluxo](flow.md), o último mock controla os cabeçalhos.

## 500 em mapas de contrato

Se receber `Failed to apply math operations.`, confira se cada item contém o campo numérico usado por `math`. Por exemplo, `cost.total*2` exige um valor numérico em `cost.total`. Um valor ausente, nulo ou booleano interrompe o mapa. Se a mensagem for `Failed to format values.`, confira o formato da data de entrada.

O primeiro erro interrompe as operações seguintes, com ou sem `sequence`. Uma lista com um item inválido não produz uma resposta parcial. Se o erro ocorreu em `trigger.after`, a action já foi executada. Confira o resultado no destino antes de repetir o pedido.

## 502 Bad Gateway

Uma conexão recusada ou uma resposta HTTP interrompida pode gerar 502. Se o destino recebeu o pedido, ele pode ter concluído a operação antes da desconexão. Confira o resultado antes de reenviar uma operação irreversível. Respostas HTTP completas do destino mantêm o status original.
