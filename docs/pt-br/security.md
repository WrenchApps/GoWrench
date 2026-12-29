# Autenticação e acesso

`api.authorization` verifica quem chama o GoWrench. `tokenCredentials` configura a identidade que o GoWrench usa ao chamar outro serviço. Uma opção não ativa a outra.

## JWT · jwt.yaml

Aponte `jwksUrl` para o conjunto de chaves do emissor. Com autorização na API, apenas as rotas marcadas `enableAnonymous: true` dispensam essa verificação.

```yaml
service: {name: private, version: "1"}
api:
  authorization:
    type: jwks
    jwksUrl: https://issuer.example.invalid/keys
    algorithm: RS256
  endpoints:
    - {route: /private, method: get, actionId: ok}
    - {route: /public, method: get, actionId: ok, enableAnonymous: true}
actions:
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: ok}
```

```bash
curl -i http://127.0.0.1:9090/public
curl -i http://127.0.0.1:9090/private
curl -i -H "Authorization: Bearer $TOKEN" http://127.0.0.1:9090/private
```

Em Bash, defina `TOKEN` com um token de teste válido para o emissor configurado. Espere 200, 401 e 200. Uma rota com `roles`, `scopes` ou `claims` pode retornar 403 quando o token é válido, mas o acesso é insuficiente. O campo `algorithm` é obrigatório na configuração. A rotina de validação atual não usa esse campo para restringir explicitamente o método do JWT. Confira também os requisitos de emissor e audiência da sua aplicação antes de expor a rota.

## HMAC · hmac.yaml

```yaml
service: {name: private, version: "1"}
api:
  authorization:
    type: hmac
    algorithm: SHA-256
    key: "{{WEBHOOK_KEY}}"
    signatureRef: "{{wrenchContext.request.headers.X-Signature}}"
    concatenateFields: ["{{bodyContext.currentBody}}"]
  endpoints:
    - {route: /webhook, method: post, actionId: ok}
actions:
  - id: ok
    type: httpRequestMock
    http:
      mock: {statusCode: 200, contentType: text/plain, body: ok}
```

Injete `WEBHOOK_KEY` no ambiente. O verificador concatena os campos na ordem declarada, sem separador, e compara o HMAC hexadecimal em minúsculas com `X-Signature`. Neste exemplo o corpo precisa coincidir byte a byte. Sem assinatura válida o resultado é 401.

## Credenciais de saída · outbound.yaml

```yaml
service: {name: gateway, version: "1"}
tokenCredentials:
  - id: catalog
    type: client_credentials
    authEndpoint: https://issuer.example.invalid/token
    clientCredential:
      clientId: "{{CATALOG_ID}}"
      clientSecret: "{{CATALOG_SECRET}}"
api:
  endpoints:
    - {route: /catalog, method: get, actionId: fetch}
actions:
  - id: fetch
    type: httpRequest
    http:
      request:
        method: get
        tokenCredentialId: catalog
        url: https://catalog.example.invalid/items
        headers:
          X-Request-ID: "{{wrenchContext.request.headers.X-Request-ID}}"
```

Troque os dois endereços e injete `CATALOG_ID` e `CATALOG_SECRET`. O `tokenCredentialId` deve apontar para uma credencial existente. Para `basic` use `basic.username` e `basic.password`. Para `custom_authentication` configure `custom.method`, o mapeamento da resposta e `forceReload`, por exemplo `15m`. Verifique `/hc` após a primeira aquisição.

[Rotação de chaves e TLS](reference.md)
