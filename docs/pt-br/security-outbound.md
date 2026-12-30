# Limite os destinos das requisições do gateway

Faça a rota `/catalog` buscar uma lista de itens em um destino autorizado. Neste exemplo local, outra rota, `/items`, simula o serviço de catálogo. As duas rodam no mesmo contêiner, sem servidor externo.

## Teste o catálogo local

Salve o conteúdo abaixo em `outbound-security.yaml`. A exceção para o endereço local permite que o exemplo chame o próprio servidor HTTP.

```yaml
service: {name: local-catalog, version: "1"}
outbound:
  allowedOrigins: ["http://127.0.0.1:9090"]
  allowedPrivateCIDRs: ["127.0.0.1/32"] # Local demo only
api:
  endpoints:
    - {route: /catalog, method: get, actionId: fetch}
    - {route: /items, method: get, actionId: sample}
actions:
  - id: fetch
    type: httpRequest
    http:
      request: {method: get, url: "http://127.0.0.1:9090/items"}
  - id: sample
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: application/json, body: '{"items":[]}'}
```

No Bash, na mesma pasta, defina `IMAGE` com uma imagem de homologação do GoWrench 1.2 que inclua o recurso. Use Docker com contêineres Linux e a porta 9090 livre. Deixe este terminal aberto.

```bash
docker run --rm -p 127.0.0.1:9090:9090 -e PATH_FILE_CONFIG=/demo.yaml \
  -v "${PWD}/outbound-security.yaml:/demo.yaml:ro" "${IMAGE:?Defina IMAGE primeiro}"
```

Em outro terminal, rode `curl -i http://127.0.0.1:9090/catalog`. Espere HTTP 200 e `{"items":[]}`. Pare com Ctrl+C, remova a linha `allowedPrivateCIDRs`, reinicie e repita o pedido. Espere HTTP 502 porque o destino aponta para o próprio contêiner. Encerre com Ctrl+C.

## Conecte seu serviço

Substitua a URL pela do seu serviço, use HTTPS e liste a origem exata. Remova a rota simulada, a action de mock e a exceção local. Em caso de 502, compare o protocolo, a grafia do host e a porta explícita. Confira os endereços resolvidos e possíveis redirecionamentos.

- Omitir `outbound` preserva o comportamento anterior. Ao defini-lo, preencha `allowedOrigins` com pelo menos uma origem. Cada entrada contém apenas o protocolo HTTP ou HTTPS, o host e a porta opcional. Não use curinga, caminho ou barra final. Qualquer caminho dessas origens é permitido. A porta explícita difere da implícita.
- A cada nova conexão, o gateway verifica o endereço de rede escolhido. Por padrão, bloqueia endereços privados e locais de loopback. Para permitir exceções, use `allowedPrivateCIDRs`, uma lista de prefixos de rede como `10.1.2.0/24`. São aceitas apenas redes privadas ou de loopback. As exceções valem para **todas as origens listadas**. Prefira intervalos pequenos. Endereços de enlace local continuam bloqueados.
- O gateway recusa credenciais na URL, `insecure: true` e o seguimento de redirecionamentos. Neste exemplo, uma tentativa bloqueada gera uma falha de integração (502).
- A regra cobre todas as actions `httpRequest`, inclusive em rotas de proxy e streaming. A obtenção de tokens e chaves e as demais integrações ficam fora desse escopo. Mantenha também os controles de saída da rede.
