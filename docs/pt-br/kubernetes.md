# Kubernetes · Helm

## Instalar pelo GHCR

Use Helm 3.8+ com suporte a OCI. Nos guias de RC e sem versão, defina CHART_VERSION com a versão exata do resumo de uma publicação bem-sucedida do chart. Só os guias oficiais preenchem esse valor. Use um namespace novo para este teste independente.

```bash
helm upgrade --install gateway oci://ghcr.io/wrenchapps/charts/gowrench --version "$CHART_VERSION" \
  --namespace gw-check --create-namespace --wait
kubectl -n gw-check port-forward svc/gw-gateway 8080:80
```

Em outro terminal, execute `curl http://localhost:8080/hello` (200, `{"message":"hello"}`). Remova com `helm uninstall gateway -n gw-check`. Para usar sua API, acrescente `--set-file manifest=path/to/config.yaml`.

O build Docker não publica charts. Quando o workflow chegar à main, use Actions → Publish RC Helm chart → Run workflow e selecione rc/X.Y. Antes, aguarde o sucesso do build Docker desse commit. O job manual associa a imagem X.Y-rc.N ao chart X.Y.0-rc.N. Até lá, use o pacote do PR. Só o fluxo aprovado de release publica X.Y.0 com a imagem X.Y. O zero atende ao SemVer do Helm. PRs disponibilizam apenas um arquivo de revisão no Actions. Baixe e descompacte gowrench-chart-review e use o caminho do .tgz no lugar da referência OCI e da versão.

A publicação usa GITHUB_TOKEN com packages: write. Em caso de 403, confira as regras de criação de pacotes da organização e conceda escrita ao repositório em Manage Actions access para pacotes existentes. A visibilidade do pacote independe do repositório público. Pacotes públicos permitem download anônimo. Para pacotes privados use helm registry login ghcr.io com token clássico com read:packages via stdin.

## Teste local com dois Services privados

Execute na raiz do repositório com Helm 3, kubectl, um cluster descartável Kubernetes 1.23+ Linux amd64 e DNS interno. O chart acompanha a RC 1.2. A demonstração não tem autenticação. Mantenha o acesso privado.

Salve o exemplo como `docs/examples/kubernetes.yaml`. O proxy de pedidos remove o prefixo e preserva o sufixo e a consulta. Uma rota POST explícita atende o caminho exato sem barra final.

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

Use Bash em um namespace novo. Os Pods de demonstração devolvem as requisições usando a imagem pública do Node.

```bash
kubectl create namespace gw-demo
for app in orders payments; do
  kubectl -n gw-demo run "$app" --image=node:22-alpine --env="APP=$app" --port=8080 --command -- node -e '
require("http").createServer((req,res)=>{
  let body="";
  req.on("data",chunk=>body+=chunk);
  req.on("end",()=>setTimeout(()=>{
    res.setHeader("X-Backend",process.env.APP);
    res.end(JSON.stringify([process.env.APP,req.method,req.url,body]));
  },req.url.includes("slow")?5000:0));
}).listen(8080)'
  kubectl -n gw-demo expose pod "$app" --port=8080
done
kubectl -n gw-demo wait --for=condition=Ready pod/orders pod/payments --timeout=120s
helm upgrade --install demo charts/gowrench -n gw-demo --wait \
  --set-file manifest=docs/examples/kubernetes.yaml
kubectl -n gw-demo port-forward svc/gw-demo 8080:80
```

Em outro terminal, espere HTTP 200 e X-Backend igual a orders e depois payments. Confira /42?expand=items e o JSON original nas respectivas respostas.

```bash
curl -i 'http://localhost:8080/orders/42?expand=items'
curl -i -H 'Content-Type: application/json' -d '{"id":42}' http://localhost:8080/payments
```

## Configuração e exposição

Consulte charts/gowrench/values.yaml. Os padrões incluem duas réplicas, GET /hello (200), ClusterIP na porta 80 apontando para 9090, imagem wrenchapps/wrench:1.2-rc.124 (image.tag vazio usa appVersion), reservas de CPU e memória de 100m/64Mi e limites de 500m/256Mi. Ajuste resources conforme a carga.

- Com um provedor de balanceamento, acrescente `--set service.type=LoadBalancer` ao comando Helm. Use service.annotations para o provedor. Consulte o endereço com `kubectl -n gw-demo get svc gw-demo`. Repita as chamadas nesse endereço. Sem provedor o endereço pode ficar pendente.
- Como alternativa, mantenha ClusterIP e configure um controlador de Ingress com `--set ingress.enabled=true,ingress.host=api.example.com,ingress.className=nginx,ingress.tlsSecret=gateway-tls`. O host é obrigatório. O controlador termina TLS com um Secret de certificado existente. O Service usa HTTP. Restrinja / e /hc na borda, autentique clientes e remova cabeçalhos de encaminhamento não confiáveis. Só confie em IPs de clientes informados por proxies controlados.
- Defina existingSecret para importar variáveis de um Secret dedicado no mesmo namespace. Use referências como {{API_TOKEN}} no manifesto. Nunca inclua segredos nos valores ou ConfigMaps. Reinicie os Pods após a rotação.
- Ingress e escalonamento automático vêm desativados. autoscaling.enabled exige reserva de CPU e API de métricas. O HPA substitui replicaCount (2–6 Pods, CPU a 75%). Configure o mesmo Redis e chaves entre réplicas para rate limit e idempotência. Caches em memória são locais ao processo. O chart não provisiona armazenamento compartilhado.

## Atualização e limpeza

Edite service.version e repita o comando Helm. O checksum do manifesto inicia uma atualização gradual com um Pod extra e zero indisponíveis. /hc valida a configuração para receber tráfego e TCP verifica se o processo responde. O prazo de término é de 45 segundos, incluindo 5 de espera no preStop para atualizar o roteamento e 30 para desligamento (imagens próprias precisam de /bin/sleep). Durante a atualização, envie GETs repetidos e uma chamada lenta a /orders/slow pelo balanceador. Verifique respostas perdidas e códigos diferentes de 200. O redirecionamento local de porta se conecta a um Pod e pode cair.

```bash
kubectl -n gw-demo rollout status deployment/gw-demo
helm uninstall demo -n gw-demo
kubectl -n gw-demo delete service,pod orders payments
```
