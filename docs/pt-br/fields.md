# Índice de campos YAML

Os caminhos começam na raiz do manifesto. Cada [] indica um item de lista. Os tipos descrevem a leitura do YAML. Consulte [configuração](configuration.md) para combinações obrigatórias e padrões.

## securityPolicies

Caminho | Tipo
---|---
`securityPolicies[]` | lista de objeto
`securityPolicies[].id` | texto
`securityPolicies[].trustedProxies[]` | lista de texto
`securityPolicies[].allow[]` | lista de texto
`securityPolicies[].deny[]` | lista de texto
`securityPolicies[].allowedCountries[]` | lista de texto
`securityPolicies[].removeHeaders[]` | lista de texto
`securityPolicies[].allowedPropagation[]` | lista de texto
`securityPolicies[].responseHeaders` | mapa
`securityPolicies[].apiKey` | objeto
`securityPolicies[].apiKey.ids[]` | lista de texto
`securityPolicies[].apiKey.requiredScopes[]` | lista de texto
`securityPolicies[].antiReplay` | objeto
`securityPolicies[].antiReplay.redisConnectionId` | texto
`securityPolicies[].antiReplay.key` | texto
`securityPolicies[].antiReplay.windowSeconds` | inteiro
`securityPolicies[].introspection` | objeto
`securityPolicies[].introspection.url` | texto
`securityPolicies[].introspection.clientId` | texto
`securityPolicies[].introspection.clientSecret` | texto
`securityPolicies[].introspection.requiredScopes[]` | lista de texto
`securityPolicies[].authorizationUrl` | texto
`securityPolicies[].wafUrl` | texto
`securityPolicies[].audit` | bool
`securityPolicies[].maskTraceTags[]` | lista de texto

## apiKeys

Caminho | Tipo
---|---
`apiKeys[]` | lista de objeto
`apiKeys[].id` | texto
`apiKeys[].keyHash` | texto
`apiKeys[].scopes[]` | lista de texto
`apiKeys[].expiresAt` | texto

## schemas

Caminho | Tipo
---|---
`schemas[]` | lista de mapa

## outbound

Caminho | Tipo
---|---
`outbound` | objeto
`outbound.allowedOrigins[]` | lista de texto
`outbound.allowedPrivateCIDRs[]` | lista de texto

## connections

Caminho | Tipo
---|---
`connections` | objeto
`connections.storage[]` | lista de objeto
`connections.storage[].id` | texto
`connections.storage[].provider` | texto
`connections.storage[].local` | objeto
`connections.storage[].local.root` | texto
`connections.storage[].s3` | objeto
`connections.storage[].s3.bucket` | texto
`connections.storage[].s3.region` | texto
`connections.storage[].s3.endpoint` | texto
`connections.storage[].s3.pathStyle` | bool
`connections.nats[]` | lista de objeto
`connections.nats[].id` | texto
`connections.nats[].serverAddress` | texto
`connections.kafka[]` | lista de objeto
`connections.kafka[].id` | texto
`connections.kafka[].bootstrapServers` | texto
`connections.kafka[].connectionType` | texto
`connections.redis[]` | lista de objeto
`connections.redis[].id` | texto
`connections.redis[].addresses[]` | lista de texto
`connections.redis[].password` | texto
`connections.redis[].db` | inteiro
`connections.redis[].tls` | dinâmico
`connections.dynamodb` | objeto
`connections.dynamodb.local` | bool
`connections.dynamodb.localEndpoint` | texto
`connections.dynamodb.localAwsAccessKeyId` | texto
`connections.dynamodb.localAwsSecretAccessKey` | texto
`connections.dynamodb.localAwsRegion` | texto
`connections.dynamodb.tables[]` | lista de objeto
`connections.dynamodb.tables[].id` | texto
`connections.dynamodb.tables[].name` | texto
`connections.dynamodb.tables[].partitionKeyName` | texto
`connections.dynamodb.tables[].sortKeyName` | texto

## api

Caminho | Tipo
---|---
`api` | objeto
`api.mtls` | objeto
`api.mtls.tlsId` | texto
`api.defaultSecurityPolicyId` | texto
`api.endpoints[]` | lista de objeto
`api.endpoints[].responseSchemaId` | texto
`api.endpoints[].projectResponse` | bool
`api.endpoints[].flow[]` | lista de objeto
`api.endpoints[].flow[].parallel[]` | lista de texto
`api.endpoints[].flow[].actionId` | texto
`api.endpoints[].flow[].if` | texto
`api.endpoints[].flow[].equals` | texto
`api.endpoints[].flow[].then[]` | lista de texto
`api.endpoints[].flow[].else[]` | lista de texto
`api.endpoints[].flow[].switch` | texto
`api.endpoints[].flow[].cases` | mapa
`api.endpoints[].flow[].default[]` | lista de texto
`api.endpoints[].schemaId` | texto
`api.endpoints[].securityPolicyId` | texto
`api.endpoints[].streamResponse` | bool
`api.endpoints[].http` | objeto
`api.endpoints[].http.maxRequestBodySize` | tamanho
`api.endpoints[].http.maxResponseBodySize` | tamanho
`api.endpoints[].route` | texto
`api.endpoints[].method` | texto
`api.endpoints[].actionId` | texto
`api.endpoints[].flowActionId[]` | lista de texto
`api.endpoints[].enableAnonymous` | bool
`api.endpoints[].roles[]` | lista de texto
`api.endpoints[].scopes[]` | lista de texto
`api.endpoints[].claims[]` | lista de texto
`api.endpoints[].isProxy` | bool
`api.endpoints[].idempId` | texto
`api.endpoints[].rateLimitId` | texto
`api.authorization` | objeto
`api.authorization.issuer` | texto
`api.authorization.audiences[]` | lista de texto
`api.authorization.requireExpiration` | bool
`api.authorization.clockSkewInSeconds` | inteiro
`api.authorization.type` | texto
`api.authorization.jwksUrl` | texto
`api.authorization.jwksRefreshIntervalInSeconds` | inteiro
`api.authorization.algorithm` | texto
`api.authorization.kid` | texto
`api.authorization.key` | texto
`api.authorization.signatureRef` | texto
`api.authorization.concatenateFields[]` | lista de texto
`api.cors` | objeto
`api.cors.origins[]` | lista de texto
`api.cors.methods[]` | lista de texto
`api.cors.headers[]` | lista de texto

## service

Caminho | Tipo
---|---
`service` | objeto
`service.requireTLSVerification` | bool
`service.http` | objeto
`service.http.maxRequestBodySize` | tamanho
`service.http.maxResponseBodySize` | tamanho
`service.http.readHeaderTimeout` | duração
`service.http.readTimeout` | duração
`service.http.writeTimeout` | duração
`service.http.idleTimeout` | duração
`service.http.requestTimeout` | duração
`service.name` | texto
`service.version` | texto
`service.otel` | objeto
`service.otel.collectorUrl` | texto
`service.otel.enable` | bool
`service.otel.traceConsoleExport` | bool
`service.otel.metricConsoleExport` | bool
`service.otel.traceTags` | mapa
`service.aws` | objeto
`service.aws.region` | texto
`service.aws.secret` | objeto
`service.aws.secret.secretsName[]` | lista de texto
`service.configs` | objeto
`service.configs.httpHeadersPrefixPropagation` | texto
`service.hideBodyLogs` | bool

## contract

Caminho | Tipo
---|---
`contract` | objeto
`contract.maps[]` | lista de objeto
`contract.maps[].operations[]` | lista de objeto
`contract.maps[].operations[].op` | texto
`contract.maps[].operations[].field` | texto
`contract.maps[].operations[].to` | texto
`contract.maps[].operations[].value` | texto
`contract.maps[].operations[].find` | texto
`contract.maps[].operations[].fields[]` | lista de texto
`contract.maps[].operations[].key` | texto
`contract.maps[].operations[].each` | texto
`contract.maps[].operations[].whenStatus` | inteiro
`contract.maps[].id` | texto
`contract.maps[].rename[]` | lista de texto
`contract.maps[].remove[]` | lista de texto
`contract.maps[].sequence[]` | lista de texto
`contract.maps[].new[]` | lista de texto
`contract.maps[].duplicate[]` | lista de texto
`contract.maps[].parse` | objeto
`contract.maps[].parse.whenEquals[]` | lista de texto
`contract.maps[].parse.toArray[]` | lista de texto
`contract.maps[].parse.toMap[]` | lista de texto
`contract.maps[].parse.toDate[]` | lista de texto
`contract.maps[].format` | objeto
`contract.maps[].format.date[]` | lista de texto
`contract.maps[].math[]` | lista de texto
`contract.maps[].concatenate[]` | lista de texto

## actions

Caminho | Tipo
---|---
`actions[]` | lista de objeto
`actions[].objectStorage` | objeto
`actions[].objectStorage.connectionId` | texto
`actions[].objectStorage.provider` | texto
`actions[].objectStorage.operation` | texto
`actions[].objectStorage.key` | texto
`actions[].objectStorage.prefix` | texto
`actions[].objectStorage.after` | texto
`actions[].objectStorage.limit` | inteiro
`actions[].objectStorage.maxBytes` | inteiro
`actions[].id` | texto
`actions[].type` | texto
`actions[].http` | objeto
`actions[].http.request` | objeto
`actions[].http.request.circuitBreaker` | objeto
`actions[].http.request.circuitBreaker.enabled` | bool
`actions[].http.request.circuitBreaker.failureThreshold` | inteiro
`actions[].http.request.circuitBreaker.openTimeout` | duração
`actions[].http.request.circuitBreaker.halfOpenRequests` | inteiro
`actions[].http.request.method` | texto
`actions[].http.request.url` | texto
`actions[].http.request.headers` | mapa
`actions[].http.request.tokenCredentialId` | texto
`actions[].http.request.insecure` | bool
`actions[].http.request.tlsId` | texto
`actions[].http.response` | objeto
`actions[].http.response.mapFixedHeaders` | mapa
`actions[].http.response.mapResponseHeaders[]` | lista de texto
`actions[].http.mock` | objeto
`actions[].http.mock.body` | texto
`actions[].http.mock.contentType` | texto
`actions[].http.mock.headers` | mapa
`actions[].http.mock.statusCode` | texto
`actions[].http.mock.mirrorBody` | bool
`actions[].sns` | objeto
`actions[].sns.topicArn` | texto
`actions[].sns.fifo` | objeto
`actions[].sns.fifo.groupId` | texto
`actions[].sns.fifo.deduplicationId` | texto
`actions[].sns.filters[]` | lista de texto
`actions[].trigger` | objeto
`actions[].trigger.before` | objeto
`actions[].trigger.before.contractMapId` | texto
`actions[].trigger.after` | objeto
`actions[].trigger.after.contractMapId` | texto
`actions[].file` | objeto
`actions[].file.path` | texto
`actions[].file.response` | objeto
`actions[].file.response.contentType` | texto
`actions[].file.response.headers` | mapa
`actions[].file.response.statusCode` | inteiro
`actions[].nats` | objeto
`actions[].nats.connectionId` | texto
`actions[].nats.isStream` | bool
`actions[].nats.subjectName` | texto
`actions[].kafka` | objeto
`actions[].kafka.connectionId` | texto
`actions[].kafka.topicName` | texto
`actions[].kafka.messageKey` | texto
`actions[].kafka.headers` | mapa
`actions[].func` | objeto
`actions[].func.hash` | objeto
`actions[].func.hash.alg` | texto
`actions[].func.hash.key` | texto
`actions[].func.sign` | objeto
`actions[].func.sign.keyId` | texto
`actions[].func.sign.algorithm` | texto
`actions[].func.vars` | mapa
`actions[].func.concatenate[]` | lista de texto
`actions[].func.command` | texto
`actions[].dynamodb` | objeto
`actions[].dynamodb.tableId` | texto
`actions[].dynamodb.command` | texto
`actions[].dynamodb.key` | objeto
`actions[].dynamodb.key.partitionKeyValue` | texto
`actions[].dynamodb.key.sortKeyValue` | texto
`actions[].body` | objeto
`actions[].body.preserveCurrentBody` | bool
`actions[].body.use` | texto
`actions[].runEvenIfFlowHasError` | bool

## tokenCredentials

Caminho | Tipo
---|---
`tokenCredentials[]` | lista de objeto
`tokenCredentials[].id` | texto
`tokenCredentials[].type` | texto
`tokenCredentials[].authEndpoint` | texto
`tokenCredentials[].isOpaque` | bool
`tokenCredentials[].tlsId` | texto
`tokenCredentials[].insecure` | bool
`tokenCredentials[].clientCredential` | objeto
`tokenCredentials[].clientCredential.clientId` | texto
`tokenCredentials[].clientCredential.clientSecret` | texto
`tokenCredentials[].clientCredential.audiance` | texto
`tokenCredentials[].basic` | objeto
`tokenCredentials[].basic.username` | texto
`tokenCredentials[].basic.password` | texto
`tokenCredentials[].forceReload` | texto
`tokenCredentials[].custom` | objeto
`tokenCredentials[].custom.method` | texto
`tokenCredentials[].custom.requestBody` | mapa
`tokenCredentials[].custom.requestHeaders` | mapa
`tokenCredentials[].custom.configs` | objeto
`tokenCredentials[].custom.configs.accessTokenPropertyName` | texto
`tokenCredentials[].custom.configs.tokenType` | texto
`tokenCredentials[].custom.configs.headerName` | texto
`tokenCredentials[].disabled` | bool

## idemps

Caminho | Tipo
---|---
`idemps[]` | lista de objeto
`idemps[].id` | texto
`idemps[].redisConnectionId` | texto
`idemps[].key` | texto
`idemps[].scope` | texto
`idemps[].ttlInSeconds` | inteiro
`idemps[].unknownResultTtlInSeconds` | inteiro

## rateLimits

Caminho | Tipo
---|---
`rateLimits[]` | lista de objeto
`rateLimits[].id` | texto
`rateLimits[].redisConnectionId` | texto
`rateLimits[].routeEnabled` | bool
`rateLimits[].keys[]` | lista de texto
`rateLimits[].requestsPerSecond` | inteiro
`rateLimits[].requestsPerMinute` | inteiro
`rateLimits[].burstLimit` | inteiro

## keys

Caminho | Tipo
---|---
`keys[]` | lista de objeto
`keys[].id` | texto
`keys[].privateRsaKeyDERBase64` | texto

## tls

Caminho | Tipo
---|---
`tls[]` | lista de objeto
`tls[].id` | texto
`tls[].type` | texto
`tls[].certificateBase64` | texto
`tls[].intermediateBase64` | texto
`tls[].caBase64` | texto
`tls[].serverName` | texto
`tls[].keyId` | texto
