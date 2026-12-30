# Restringir o acesso por token e certificado

Para aceitar apenas tokens emitidos para a sua API, comece pelo [exemplo JWT](security.md). O serviço consulta as chaves públicas do emissor de teste (JWKS). Antes de iniciar a versão 1.2, confira estes pontos.

- Agora `algorithm` restringe a assinatura. Informe o algoritmo usado pelo emissor, entre RS256/384/512, PS256/384/512, ES256/384/512 e EdDSA. Uma configuração incompatível pode impedir a inicialização. Um token com algoritmo diferente recebe 401.
- Os escopos agora são comparados por palavra inteira no campo `scope` separado por espaços. Se a rota exige `read`, o valor `read:all` sozinho recebe 403.
- As opções a seguir valem apenas para `type: jwks`. Omitir `issuer` e `audiences` deixa respectivamente `iss` e `aud` sem restrição adicional. Quando configurados, exija correspondência exata de emissor e pelo menos uma audiência da lista, que deve conter valores não vazios.
- Por padrão, `requireExpiration` é falso. O servidor verifica `exp` quando presente e exige o campo se a opção for verdadeira. A tolerância de relógio `clockSkewInSeconds` aceita de 0 a 300 segundos (padrão 0) para expiração, início da validade (`nbf`) e emissão (`iat`). Teste com um token destinado a outra audiência e espere 401.

## Exigir certificado de cliente em todas as rotas

O TLS mútuo (mTLS) valida o certificado do cliente antes do HTTP. Comece com o [exemplo local hello.yaml](/examples/hello.yaml). Salve uma cópia como `mtls.yaml` na raiz do projeto. Acrescente os blocos abaixo e coloque `mtls` dentro do `api` existente, preservando `endpoints`.

```yaml
keys:
  - id: server-key
    privateRsaKeyDERBase64: "{{SERVER_KEY_B64}}"
tls:
  - id: listener
    type: pem
    certificateBase64: "{{SERVER_CERT_B64}}"
    caBase64: "{{CLIENT_CA_B64}}" # Apenas autoridades confiáveis para clientes
    keyId: server-key
api:
  mtls: {tlsId: listener}
```

Use certificados de teste. Exporte as três variáveis em Base64 sem quebras de linha. Use a chave RSA do servidor em DER (PKCS#1 ou PKCS#8), o certificado do servidor para `localhost` em PEM e as autoridades certificadoras dos clientes em PEM. Se necessário, forneça a cadeia intermediária do servidor em `intermediateBase64`. Em Bash com Go 1.26, execute na raiz do projeto.

```bash
PATH_FILE_CONFIG="$PWD/mtls.yaml" go run ./app/cmd
```

Em outro terminal, use os arquivos de teste da autoridade do servidor, do certificado do cliente e da sua chave. A primeira chamada deve falhar na conexão e a segunda retornar 200 com a saudação.

```bash
curl -i --cacert server-ca.pem https://localhost:9090/hello
curl -i --cacert server-ca.pem --cert client.pem --key client.key https://localhost:9090/hello
```

Sem `api.mtls`, o servidor mantém HTTP. Ao ativar, todo o serviço exige TLS 1.2 ou superior e certificado de cliente, inclusive `/hc` e rotas anônimas. Adapte as sondas e o proxy antes de instalar. Uma falha de conexão pode indicar autoridade incorreta ou nome do servidor incompatível. O servidor usa apenas as autoridades configuradas para os clientes. Pare com Ctrl+C e remova a cópia `mtls.yaml`.
