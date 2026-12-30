# GoWrench no Kubernetes com Helm

Vamos colocar uma API no ar e testar `GET /hello` pelo seu computador. O Helm instala o GoWrench a partir de um pacote chamado *chart*. Ele já traz uma API de exemplo, então você pode começar sem escrever YAML.

Use um cluster de teste Kubernetes 1.23 ou superior com nós Linux amd64, Helm 3.8+ e `kubectl`. Abra um terminal Bash na raiz do repositório, onde fica `charts/gowrench`. Confira se `kubectl config current-context` aponta para o cluster de teste e reserve o namespace `gw-check` para este exemplo.

## 1. Instale o GoWrench

```bash
helm upgrade --install gateway ./charts/gowrench --namespace gw-check --create-namespace --wait
```

`gateway` é o nome desta instalação. O chart cria o serviço `gw-gateway`, acessível apenas dentro do cluster por padrão. O comando espera até que a aplicação esteja pronta.

## 2. Teste pelo seu computador

O comando abaixo liga a porta 8080 do seu computador à porta 80 do serviço. Deixe esse terminal aberto.

```bash
kubectl -n gw-check port-forward svc/gw-gateway 8080:80
```

Em **outro terminal**, faça a requisição.

```bash
curl -i http://localhost:8080/hello
```

Você deve receber HTTP 200 e o corpo abaixo.

```json
{"message":"hello"}
```

Se a porta 8080 estiver ocupada, use `8081:80` e troque a porta no `curl`. Se a instalação não terminar, execute `kubectl -n gw-check get pods` para conferir se os contêineres iniciaram.

## 3. Use o YAML da sua API

Para experimentar sua API, pare o encaminhamento com Ctrl+C. Troque `minha-api.yaml` pelo caminho do seu manifesto completo do GoWrench.

```bash
helm upgrade gateway ./charts/gowrench -n gw-check --wait \
  --set-file manifest=minha-api.yaml
```

Seu arquivo substitui a API de exemplo, incluindo `/hello`. Repita o `port-forward` do passo 2 e chame uma rota do seu YAML. Se a API usa credenciais, mantenha os valores em um Secret do mesmo namespace e informe o nome com `--set existingSecret=meu-secret`.

## Como encerrar o teste

Pare o `port-forward` com Ctrl+C. Remova a instalação quando terminar. O namespace permanece disponível.

```bash
helm uninstall gateway -n gw-check
```

## Alternativa para quem já tem a versão publicada

Se você tem acesso ao pacote publicado, pode substituir o comando do passo 1 pelo seguinte. Se o comando mostrar `$CHART_VERSION`, defina essa variável com a versão exata do pacote Helm disponível no registro do GitHub. Sem uma versão publicada, use o chart local do passo 1.

```bash
helm upgrade --install gateway oci://ghcr.io/wrenchapps/charts/gowrench --version "$CHART_VERSION" \
  --namespace gw-check --create-namespace --wait
```

Para usar seu YAML nessa instalação, acrescente `--set-file manifest=minha-api.yaml` ao comando acima.

## Exemplo opcional · uma API para dois serviços

Imagine uma loja com dois serviços internos. O cliente acessa um único endereço e o GoWrench escolhe o destino pelo caminho.

Requisição do cliente | O que chega ao serviço
---|---
`GET /orders/42?expand=items` | `GET http://orders:8080/42?expand=items`
`POST /payments` | `POST http://payments:8080/` com o mesmo corpo

Veja o arquivo `docs/examples/kubernetes.yaml`. Na primeira rota, `isProxy: true` remove o prefixo `/orders` e mantém o restante do caminho e a consulta. A segunda aceita POST no caminho exato `/payments`. `mapResponseHeaders` repassa o cabeçalho `X-Backend` quando o serviço o envia.

```yaml
service:
  name: gateway
  version: 1.0.0
api:
  endpoints:
    - {route: /orders, isProxy: true, actionId: orders}
    - {route: /payments, method: post, actionId: payments}
actions:
  - id: orders
    type: httpRequest
    http:
      request:
        url: http://orders:8080
      response:
        mapResponseHeaders: ["X-Backend:X-Backend"]
  - id: payments
    type: httpRequest
    http:
      request:
        method: post
        url: http://payments:8080/
      response:
        mapResponseHeaders: ["X-Backend:X-Backend"]
```

**Já tem serviços próprios?** Ajuste os dois campos `url` para endereços acessíveis de dentro do cluster e use o arquivo no passo 3. Você pode pular o restante da demonstração.

### Simule os dois serviços

![O GoWrench encaminha GET /orders/42 para orders e POST /payments para payments.](../assets/helm-services.svg)

Use um namespace novo, `gw-demo`. O script cria dois servidores temporários que devolvem o nome do serviço, método, caminho e corpo recebidos. Apenas esses servidores usam a imagem pública do Node. Mantenha o teste privado, pois ele não exige autenticação.

```bash
kubectl create namespace gw-demo
for app in orders payments; do
  kubectl -n gw-demo run "$app" --image=node:22-alpine --env="APP=$app" --port=8080 --command -- node -e '
    require("http").createServer((req, res) => {
      let body = "";
      req.on("data", chunk => body += chunk);
      req.on("end", () => {
        res.setHeader("X-Backend", process.env.APP);
        res.end(JSON.stringify([process.env.APP, req.method, req.url, body]));
      });
    }).listen(8080)'
  kubectl -n gw-demo expose pod "$app" --port=8080
done
kubectl -n gw-demo wait --for=condition=Ready pod/orders pod/payments --timeout=120s
```

### Conecte o GoWrench aos serviços

Pare qualquer encaminhamento anterior na porta 8080. Instale uma segunda instância com o YAML da loja, no mesmo namespace dos servidores.

```bash
helm upgrade --install demo ./charts/gowrench -n gw-demo --wait \
  --set-file manifest=docs/examples/kubernetes.yaml
kubectl -n gw-demo port-forward svc/gw-demo 8080:80
```

### Confira quem respondeu

Em outro terminal, faça as duas chamadas.

```bash
curl -i 'http://localhost:8080/orders/42?expand=items'
curl -i -H 'Content-Type: application/json' -d '{"id":42}' http://localhost:8080/payments
```

Espere HTTP 200 nas duas respostas. Na primeira, procure `X-Backend: orders` e `/42?expand=items`. Na segunda, procure `X-Backend: payments` e o corpo enviado, exibido como texto dentro da lista JSON.

Pare o encaminhamento com Ctrl+C. Remova apenas os recursos criados para a simulação.

```bash
helm uninstall demo -n gw-demo
kubectl -n gw-demo delete service,pod orders payments
```
