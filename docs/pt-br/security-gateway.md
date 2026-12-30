# Proteger rotas com políticas reutilizáveis

## Chave de API local
Execute [security-gateway.yaml](/examples/security-gateway.yaml) com uma build da RC 1.2 pelo [guia inicial](quick-start.md). A chave de demonstração é pública. Substitua-a antes de implantar.

```yaml
service: {name: gateway, version: "1"}
apiKeys:
  - id: demo
    keyHash: "3a144c6d8b88728d4ac74c90e77c87f526b4c4df5c5cfbc51595b90070d4975b"
    scopes: [orders.read]
securityPolicies:
  - id: partner
    apiKey:
      ids: [demo]
      requiredScopes: [orders.read]
    removeHeaders: [X-User-Id]
    allowedPropagation: [X-Request-Id]
    responseHeaders:
      X-Content-Type-Options: nosniff
      X-Frame-Options: DENY
    maskTraceTags: [customer]
    audit: true
api:
  defaultSecurityPolicyId: partner
  endpoints:
    - {route: /orders, method: get, actionId: ok}
actions:
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: ok}
```

```bash
curl -i http://127.0.0.1:9090/orders
curl -i -H 'X-API-Key: local-demo-key' http://127.0.0.1:9090/orders
```

Espere 401 e depois 200 com `ok`. Ambas as respostas incluem `X-Frame-Options: DENY` e `X-Content-Type-Options: nosniff`.

Use `api.defaultSecurityPolicyId` ou substitua a política com `api.endpoints[].securityPolicyId`. A política protege os endpoints configurados, inclusive anônimos. O acesso anônimo dispensa apenas a autenticação da API. Sem os dois IDs, vale a cadeia anterior. Restrinja rotas administrativas no ingress. Listas são combinadas entre arquivos. IDs duplicados ou inexistentes impedem iniciar.

* Use `apiKeys[].id` e `keyHash` únicos (SHA-256 hexadecimal de chave aleatória de alta entropia). `expiresAt` opcional segue RFC3339. Durante a rotação liste ambos em `apiKey.ids`, depois remova a anterior e reinicie. Envie um único `X-API-Key`. O gateway remove a chave após verificar. Ausente, vencida ou inválida gera 401. Todos os `requiredScopes` devem constar em `scopes` ou o retorno é 403.
* A política bloqueia a propagação por prefixo salvo destinos em `allowedPropagation`. `removeHeaders` remove os nomes na entrada e tem precedência. O operador controla os mapeamentos explícitos das actions. Remova headers de identidade enviados pelo cliente antes de mapear valores confiáveis.
* `responseHeaders` prevalece sobre a action e vale nas recusas. Aceita os dois nomes da demonstração, Strict-Transport-Security, Content-Security-Policy, Referrer-Policy, Permissions-Policy, Cross-Origin-Opener-Policy, Cross-Origin-Resource-Policy e Cache-Control.
* `audit: true` registra política, modelo de rota, método, status e ID do consumidor no log do processo, sem credenciais nem corpo. `maskTraceTags` substitui atributos personalizados indicados por `[REDACTED]` antes de avaliar a expressão. Exclusões existentes têm precedência. O recurso não altera corpos nem higieniza logs arbitrários. Ambos vêm desligados.

## Integrações externas
Selecione os controles necessários. O exemplo combina todas as verificações. Aponte o endpoint para `perimeter`, injete os segredos e configure [Redis com ID cache](/examples/policies.yaml). Defina [limites de entrada](reference.md) antes de carregar o corpo em memória.

```yaml
securityPolicies:
  - id: perimeter
    trustedProxies: ["10.1.0.0/24"]
    allow: ["192.0.2.0/24"]
    deny: ["192.0.2.9/32"]
    allowedCountries: [BR, PT]
    introspection:
      url: https://identity.example.invalid/introspect
      clientId: gateway
      clientSecret: "{{INTROSPECTION_SECRET}}"
      requiredScopes: [orders.read]
    authorizationUrl: https://policy.example.invalid/v1/data/orders/allow
    wafUrl: https://inspection.example.invalid/check
    antiReplay:
      redisConnectionId: cache
      key: "{{REPLAY_KEY}}"
      windowSeconds: 60
```

1. Apenas conexões de `trustedProxies` podem enviar X-Forwarded-For e devem preenchê-lo. O primeiro IP não confiável da direita para a esquerda vira o cliente. O gateway substitui esse header e remove Forwarded, X-Real-IP e X-Country-Code. CIDRs aceitam IPv4 e IPv6. Deny prevalece. Allow vazio aceita os demais. O filtro de país exige ingress confiável que **sobrescreva** X-Country-Code com duas letras maiúsculas obtidas por GeoIP. País ausente ou IP bloqueado retorna 403.
2. Após autenticação da API, anti-replay exige X-Timestamp (segundos Unix na tolerância configurada de 1 a 3600 segundos para cada lado), X-Nonce (16 a 128 bytes aleatórios por requisição) e X-Signature (HMAC-SHA256 hexadecimal com segredo dedicado de pelo menos 32 bytes). Una timestamp, nonce, método, URI da requisição com query e corpo bruto com LF. Redis SET NX reserva o nonce pelo dobro da janela mais um segundo. Assinatura inválida retorna 401, repetição 409 e Redis indisponível 503. Assine de novo ao repetir mesmo após falha posterior.
3. Introspecção envia um token Bearer via POST de formulário com Basic do cliente conforme [RFC 7662](https://www.rfc-editor.org/rfc/rfc7662). Token inativo retorna 401, escopo inteiro ausente 403. Use tokens opacos em rotas sem validação JWT.
4. Autorização e adaptador WAF recebem POST HTTPS JSON com `input` contendo method, path, clientIp, consumerId e, após introspecção, subject e scopes. O WAF recebe também bodyBase64, rawQuery e contentType. Use um destino confiável para esses dados. Ambos exigem HTTP 200 e `{"result":true}` como decisão booleana do OPA. Falso gera 403. Cada serviço tem 3 segundos, sem redirecionamento, com resposta de até 64 KiB. Erro ou decisão ausente gera 503. Teste uma política de recusa e confirme zero chamadas ao backend.
5. Rate limit precede [validação de schema](security-schemas.md), idempotência e actions. Política ou schema desativa o envio direto de upload sem carregar o corpo em memória. Veja [identidade](security-identity.md) e [restrições de saída](security-outbound.md).
