# YAML field index

Paths start at the manifest root. Each [] selects one list entry. Types describe decoding. See [configuration](configuration.md) for required combinations and defaults.

## securityPolicies

Path | Type
---|---
`securityPolicies[]` | list of object
`securityPolicies[].id` | string
`securityPolicies[].trustedProxies[]` | list of string
`securityPolicies[].allow[]` | list of string
`securityPolicies[].deny[]` | list of string
`securityPolicies[].allowedCountries[]` | list of string
`securityPolicies[].removeHeaders[]` | list of string
`securityPolicies[].allowedPropagation[]` | list of string
`securityPolicies[].responseHeaders` | map
`securityPolicies[].apiKey` | object
`securityPolicies[].apiKey.ids[]` | list of string
`securityPolicies[].apiKey.requiredScopes[]` | list of string
`securityPolicies[].antiReplay` | object
`securityPolicies[].antiReplay.redisConnectionId` | string
`securityPolicies[].antiReplay.key` | string
`securityPolicies[].antiReplay.windowSeconds` | integer
`securityPolicies[].introspection` | object
`securityPolicies[].introspection.url` | string
`securityPolicies[].introspection.clientId` | string
`securityPolicies[].introspection.clientSecret` | string
`securityPolicies[].introspection.requiredScopes[]` | list of string
`securityPolicies[].authorizationUrl` | string
`securityPolicies[].wafUrl` | string
`securityPolicies[].audit` | bool
`securityPolicies[].maskTraceTags[]` | list of string

## apiKeys

Path | Type
---|---
`apiKeys[]` | list of object
`apiKeys[].id` | string
`apiKeys[].keyHash` | string
`apiKeys[].scopes[]` | list of string
`apiKeys[].expiresAt` | string

## schemas

Path | Type
---|---
`schemas[]` | list of map

## outbound

Path | Type
---|---
`outbound` | object
`outbound.allowedOrigins[]` | list of string
`outbound.allowedPrivateCIDRs[]` | list of string

## connections

Path | Type
---|---
`connections` | object
`connections.storage[]` | list of object
`connections.storage[].id` | string
`connections.storage[].provider` | string
`connections.storage[].local` | object
`connections.storage[].local.root` | string
`connections.storage[].s3` | object
`connections.storage[].s3.bucket` | string
`connections.storage[].s3.region` | string
`connections.storage[].s3.endpoint` | string
`connections.storage[].s3.pathStyle` | bool
`connections.nats[]` | list of object
`connections.nats[].id` | string
`connections.nats[].serverAddress` | string
`connections.kafka[]` | list of object
`connections.kafka[].id` | string
`connections.kafka[].bootstrapServers` | string
`connections.kafka[].connectionType` | string
`connections.redis[]` | list of object
`connections.redis[].id` | string
`connections.redis[].addresses[]` | list of string
`connections.redis[].password` | string
`connections.redis[].db` | integer
`connections.redis[].tls` | dynamic
`connections.dynamodb` | object
`connections.dynamodb.local` | bool
`connections.dynamodb.localEndpoint` | string
`connections.dynamodb.localAwsAccessKeyId` | string
`connections.dynamodb.localAwsSecretAccessKey` | string
`connections.dynamodb.localAwsRegion` | string
`connections.dynamodb.tables[]` | list of object
`connections.dynamodb.tables[].id` | string
`connections.dynamodb.tables[].name` | string
`connections.dynamodb.tables[].partitionKeyName` | string
`connections.dynamodb.tables[].sortKeyName` | string

## api

Path | Type
---|---
`api` | object
`api.mtls` | object
`api.mtls.tlsId` | string
`api.defaultSecurityPolicyId` | string
`api.endpoints[]` | list of object
`api.endpoints[].responseSchemaId` | string
`api.endpoints[].projectResponse` | bool
`api.endpoints[].flow[]` | list of object
`api.endpoints[].flow[].parallel[]` | list of string
`api.endpoints[].flow[].actionId` | string
`api.endpoints[].flow[].if` | string
`api.endpoints[].flow[].equals` | string
`api.endpoints[].flow[].then[]` | list of string
`api.endpoints[].flow[].else[]` | list of string
`api.endpoints[].flow[].switch` | string
`api.endpoints[].flow[].cases` | map
`api.endpoints[].flow[].default[]` | list of string
`api.endpoints[].schemaId` | string
`api.endpoints[].securityPolicyId` | string
`api.endpoints[].streamResponse` | bool
`api.endpoints[].http` | object
`api.endpoints[].http.maxRequestBodySize` | size
`api.endpoints[].http.maxResponseBodySize` | size
`api.endpoints[].route` | string
`api.endpoints[].method` | string
`api.endpoints[].actionId` | string
`api.endpoints[].flowActionId[]` | list of string
`api.endpoints[].enableAnonymous` | bool
`api.endpoints[].roles[]` | list of string
`api.endpoints[].scopes[]` | list of string
`api.endpoints[].claims[]` | list of string
`api.endpoints[].isProxy` | bool
`api.endpoints[].idempId` | string
`api.endpoints[].rateLimitId` | string
`api.authorization` | object
`api.authorization.issuer` | string
`api.authorization.audiences[]` | list of string
`api.authorization.requireExpiration` | bool
`api.authorization.clockSkewInSeconds` | integer
`api.authorization.type` | string
`api.authorization.jwksUrl` | string
`api.authorization.jwksRefreshIntervalInSeconds` | integer
`api.authorization.algorithm` | string
`api.authorization.kid` | string
`api.authorization.key` | string
`api.authorization.signatureRef` | string
`api.authorization.concatenateFields[]` | list of string
`api.cors` | object
`api.cors.origins[]` | list of string
`api.cors.methods[]` | list of string
`api.cors.headers[]` | list of string

## service

Path | Type
---|---
`service` | object
`service.requireTLSVerification` | bool
`service.http` | object
`service.http.maxRequestBodySize` | size
`service.http.maxResponseBodySize` | size
`service.http.readHeaderTimeout` | duration
`service.http.readTimeout` | duration
`service.http.writeTimeout` | duration
`service.http.idleTimeout` | duration
`service.http.requestTimeout` | duration
`service.name` | string
`service.version` | string
`service.otel` | object
`service.otel.collectorUrl` | string
`service.otel.enable` | bool
`service.otel.traceConsoleExport` | bool
`service.otel.metricConsoleExport` | bool
`service.otel.traceTags` | map
`service.aws` | object
`service.aws.region` | string
`service.aws.secret` | object
`service.aws.secret.secretsName[]` | list of string
`service.configs` | object
`service.configs.httpHeadersPrefixPropagation` | string
`service.hideBodyLogs` | bool

## contract

Path | Type
---|---
`contract` | object
`contract.maps[]` | list of object
`contract.maps[].operations[]` | list of object
`contract.maps[].operations[].op` | string
`contract.maps[].operations[].field` | string
`contract.maps[].operations[].to` | string
`contract.maps[].operations[].value` | string
`contract.maps[].operations[].find` | string
`contract.maps[].operations[].fields[]` | list of string
`contract.maps[].operations[].key` | string
`contract.maps[].operations[].each` | string
`contract.maps[].operations[].whenStatus` | integer
`contract.maps[].id` | string
`contract.maps[].rename[]` | list of string
`contract.maps[].remove[]` | list of string
`contract.maps[].sequence[]` | list of string
`contract.maps[].new[]` | list of string
`contract.maps[].duplicate[]` | list of string
`contract.maps[].parse` | object
`contract.maps[].parse.whenEquals[]` | list of string
`contract.maps[].parse.toArray[]` | list of string
`contract.maps[].parse.toMap[]` | list of string
`contract.maps[].parse.toDate[]` | list of string
`contract.maps[].format` | object
`contract.maps[].format.date[]` | list of string
`contract.maps[].math[]` | list of string
`contract.maps[].concatenate[]` | list of string

## actions

Path | Type
---|---
`actions[]` | list of object
`actions[].objectStorage` | object
`actions[].objectStorage.connectionId` | string
`actions[].objectStorage.provider` | string
`actions[].objectStorage.operation` | string
`actions[].objectStorage.key` | string
`actions[].objectStorage.prefix` | string
`actions[].objectStorage.after` | string
`actions[].objectStorage.limit` | integer
`actions[].objectStorage.maxBytes` | integer
`actions[].id` | string
`actions[].type` | string
`actions[].http` | object
`actions[].http.request` | object
`actions[].http.request.circuitBreaker` | object
`actions[].http.request.circuitBreaker.enabled` | bool
`actions[].http.request.circuitBreaker.failureThreshold` | integer
`actions[].http.request.circuitBreaker.openTimeout` | duration
`actions[].http.request.circuitBreaker.halfOpenRequests` | integer
`actions[].http.request.method` | string
`actions[].http.request.url` | string
`actions[].http.request.headers` | map
`actions[].http.request.tokenCredentialId` | string
`actions[].http.request.insecure` | bool
`actions[].http.request.tlsId` | string
`actions[].http.response` | object
`actions[].http.response.mapFixedHeaders` | map
`actions[].http.response.mapResponseHeaders[]` | list of string
`actions[].http.mock` | object
`actions[].http.mock.body` | string
`actions[].http.mock.contentType` | string
`actions[].http.mock.headers` | map
`actions[].http.mock.statusCode` | string
`actions[].http.mock.mirrorBody` | bool
`actions[].sns` | object
`actions[].sns.topicArn` | string
`actions[].sns.fifo` | object
`actions[].sns.fifo.groupId` | string
`actions[].sns.fifo.deduplicationId` | string
`actions[].sns.filters[]` | list of string
`actions[].trigger` | object
`actions[].trigger.before` | object
`actions[].trigger.before.contractMapId` | string
`actions[].trigger.after` | object
`actions[].trigger.after.contractMapId` | string
`actions[].file` | object
`actions[].file.path` | string
`actions[].file.response` | object
`actions[].file.response.contentType` | string
`actions[].file.response.headers` | map
`actions[].file.response.statusCode` | integer
`actions[].nats` | object
`actions[].nats.connectionId` | string
`actions[].nats.isStream` | bool
`actions[].nats.subjectName` | string
`actions[].kafka` | object
`actions[].kafka.connectionId` | string
`actions[].kafka.topicName` | string
`actions[].kafka.messageKey` | string
`actions[].kafka.headers` | map
`actions[].func` | object
`actions[].func.hash` | object
`actions[].func.hash.alg` | string
`actions[].func.hash.key` | string
`actions[].func.sign` | object
`actions[].func.sign.keyId` | string
`actions[].func.sign.algorithm` | string
`actions[].func.vars` | map
`actions[].func.concatenate[]` | list of string
`actions[].func.command` | string
`actions[].dynamodb` | object
`actions[].dynamodb.tableId` | string
`actions[].dynamodb.command` | string
`actions[].dynamodb.key` | object
`actions[].dynamodb.key.partitionKeyValue` | string
`actions[].dynamodb.key.sortKeyValue` | string
`actions[].body` | object
`actions[].body.preserveCurrentBody` | bool
`actions[].body.use` | string
`actions[].runEvenIfFlowHasError` | bool

## tokenCredentials

Path | Type
---|---
`tokenCredentials[]` | list of object
`tokenCredentials[].id` | string
`tokenCredentials[].type` | string
`tokenCredentials[].authEndpoint` | string
`tokenCredentials[].isOpaque` | bool
`tokenCredentials[].tlsId` | string
`tokenCredentials[].insecure` | bool
`tokenCredentials[].clientCredential` | object
`tokenCredentials[].clientCredential.clientId` | string
`tokenCredentials[].clientCredential.clientSecret` | string
`tokenCredentials[].clientCredential.audiance` | string
`tokenCredentials[].basic` | object
`tokenCredentials[].basic.username` | string
`tokenCredentials[].basic.password` | string
`tokenCredentials[].forceReload` | string
`tokenCredentials[].custom` | object
`tokenCredentials[].custom.method` | string
`tokenCredentials[].custom.requestBody` | map
`tokenCredentials[].custom.requestHeaders` | map
`tokenCredentials[].custom.configs` | object
`tokenCredentials[].custom.configs.accessTokenPropertyName` | string
`tokenCredentials[].custom.configs.tokenType` | string
`tokenCredentials[].custom.configs.headerName` | string
`tokenCredentials[].disabled` | bool

## idemps

Path | Type
---|---
`idemps[]` | list of object
`idemps[].id` | string
`idemps[].redisConnectionId` | string
`idemps[].key` | string
`idemps[].scope` | string
`idemps[].ttlInSeconds` | integer
`idemps[].unknownResultTtlInSeconds` | integer

## rateLimits

Path | Type
---|---
`rateLimits[]` | list of object
`rateLimits[].id` | string
`rateLimits[].redisConnectionId` | string
`rateLimits[].routeEnabled` | bool
`rateLimits[].keys[]` | list of string
`rateLimits[].requestsPerSecond` | integer
`rateLimits[].requestsPerMinute` | integer
`rateLimits[].burstLimit` | integer

## keys

Path | Type
---|---
`keys[]` | list of object
`keys[].id` | string
`keys[].privateRsaKeyDERBase64` | string

## tls

Path | Type
---|---
`tls[]` | list of object
`tls[].id` | string
`tls[].type` | string
`tls[].certificateBase64` | string
`tls[].intermediateBase64` | string
`tls[].caBase64` | string
`tls[].serverName` | string
`tls[].keyId` | string
