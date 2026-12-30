package handlers

import (
	"fmt"
	action_settings "wrench/app/manifest/action_settings"
	settings "wrench/app/manifest/application_settings"
	"wrench/app/manifest_cross_funcs"
	"wrench/app/startup/connections"
)

var ChainStatic *Chain = new(Chain)

type Chain struct {
	MapHandle map[string]Handler
}

func (chain *Chain) GetStatic() *Chain {
	return ChainStatic
}

func (chain *Chain) BuildChain(settings *settings.ApplicationSettings) {

	chain.MapHandle = make(map[string]Handler)
	if settings.Api == nil || settings.Api.Endpoints == nil {
		return
	}

	gateway, err := settings.Gateway()
	if err != nil {
		panic(err)
	} // Startup validates before serving. Never build an unprotected fallback.
	hasAuthorization := settings.Api.HasAuthorization()
	breakers := make(map[string]*circuitBreaker)

	for _, endpoint := range settings.Api.Endpoints {
		policyID := endpoint.SecurityPolicyID
		if policyID == "" {
			policyID = settings.Api.DefaultSecurityPolicyID
		}
		rule := gateway.Rules[policyID]
		schema := gateway.Schemas[endpoint.SchemaID]
		var firstHandler = new(HttpFirstHandler)
		firstHandler.MaxRequestBodySize = settings.Service.HTTPFor(endpoint.HTTP).MaxRequestBodySize

		var currentHandler Handler
		currentHandler = firstHandler

		if hasAuthorization {
			authValidatorHandler := new(AuthValidatorHandler)
			authValidatorHandler.EndpointSettings = &endpoint
			authValidatorHandler.ApiSettings = settings.Api

			currentHandler.SetNext(authValidatorHandler)
			currentHandler = authValidatorHandler
		}

		if rule != nil {
			gate := &policyHandler{rule: rule}
			currentHandler.SetNext(gate)
			currentHandler = gate
		}
		if len(endpoint.RateLimitId) > 0 {
			rateLimitHandler := new(RateLimitHandler)
			rateLimitHandler.EndpointSettings = &endpoint
			rateLimitHandler.RateLimitSettings, _ = manifest_cross_funcs.GetRateLimitSettingById(endpoint.RateLimitId)

			currentHandler.SetNext(rateLimitHandler)
			currentHandler = rateLimitHandler
		}

		if schema != nil {
			validator := &schemaHandler{schema: schema}
			currentHandler.SetNext(validator)
			currentHandler = validator
		}
		if len(endpoint.IdempId) > 0 {
			idempHandler := new(IdempHandler)
			idempHandler.EndpointSettings = &endpoint
			idempHandler.IdempSettings, _ = manifest_cross_funcs.GetIdempSettingById(endpoint.IdempId)
			idempHandler.RedisSettings, _ = manifest_cross_funcs.GetConnectionRedisSettingById(idempHandler.IdempSettings.RedisConnectionId)

			currentHandler.SetNext(idempHandler)
			currentHandler = idempHandler
		}

		if len(endpoint.ActionID) > 0 {
			action, _ := settings.GetActionById(endpoint.ActionID)
			if action == nil {
				continue
			}
			currentHandler = buildChainToAction(currentHandler, settings, action, breakers)
			if h, ok := currentHandler.(*ObjectStorageHandler); ok && endpoint.IdempId == "" {
				h.directDownload = endpoint.ResponseSchemaID == ""
				// Authorization and rate limit expressions can depend on the original body.
				if schema == nil && rule == nil && action.Trigger == nil && action.Body == nil && !hasAuthorization && endpoint.RateLimitId == "" && action.ObjectStorage.DirectUpload() {
					firstHandler.StreamUpload = true
					h.uploadLimit = firstHandler.MaxRequestBodySize
				}
			}
		} else if endpoint.Flow != nil {
			currentHandler = buildFlow(currentHandler, endpoint.Flow, settings, breakers)
		} else {
			for _, actionId := range endpoint.FlowActionID {
				action, _ := settings.GetActionById(actionId)
				if action == nil {
					continue
				}
				currentHandler = buildChainToAction(currentHandler, settings, action, breakers)
			}
		}

		if schema := gateway.Schemas[endpoint.ResponseSchemaID]; schema != nil {
			guard := &responseSchemaHandler{schema: schema, project: endpoint.ProjectResponse}
			currentHandler.SetNext(guard)
			currentHandler = guard
		}
		currentHandler.SetNext(new(HttpLastHandler))
		chainKey := chain.GetChainKey(string(endpoint.Method), endpoint.Route)
		chain.MapHandle[chainKey] = firstHandler
		if rule != nil {
			chain.MapHandle[chainKey] = &boundaryHandler{next: firstHandler, rule: rule, prefix: gateway.Prefix, route: endpoint.Route}
		}
	}
}

func buildChainToAction(currentHandler Handler, settings *settings.ApplicationSettings, action *action_settings.ActionSettings, breakers map[string]*circuitBreaker) Handler {

	if action.Trigger != nil && action.Trigger.Before != nil {
		httpContractMapHandler := new(HttpContractMapHandler)

		contractMapId := action.Trigger.Before.ContractMapId
		httpContractMapHandler.ContractMap = settings.Contract.GetContractById(contractMapId)
		httpContractMapHandler.ActionSettings = action

		currentHandler.SetNext(httpContractMapHandler)
		currentHandler = httpContractMapHandler
	}

	if action.Type == action_settings.ActionTypeHttpRequest {
		httpRequestHadler := new(HttpRequestClientHandler)
		httpRequestHadler.Outbound = settings.Outbound
		httpRequestHadler.ActionSettings = action
		httpRequestHadler.Service = settings.Service
		if action.Http != nil && action.Http.Request != nil {
			if cfg := action.Http.Request.CircuitBreaker; cfg != nil && cfg.Enabled {
				if breakers[action.Id] == nil {
					breakers[action.Id] = &circuitBreaker{cfg: *cfg}
				}
				httpRequestHadler.breaker = breakers[action.Id]
			}
		}
		currentHandler.SetNext(httpRequestHadler)
		currentHandler = httpRequestHadler
	}

	if action.Type == action_settings.ActionTypeHttpRequestMock {
		httpRequestMockHadler := new(HttpRequestClientMockHandler)
		httpRequestMockHadler.ActionSettings = action
		currentHandler.SetNext(httpRequestMockHadler)
		currentHandler = httpRequestMockHadler
	}

	if action.Type == action_settings.ActionTypeSnsPublish {
		snsPublishHandler := new(SnsPublishHandler)
		snsPublishHandler.ActionSettings = action
		currentHandler.SetNext(snsPublishHandler)
		currentHandler = snsPublishHandler
	}

	if action.Type == action_settings.ActionTypeFileReader {
		fileReaderHandler := new(FileReaderHandler)
		fileReaderHandler.ActionSettings = action
		currentHandler.SetNext(fileReaderHandler)
		currentHandler = fileReaderHandler
	}

	if action.Type == action_settings.ActionTypeNatsPublish {
		httpNatsPublishHandler := new(NatsPublishHandler)
		httpNatsPublishHandler.ActionSettings = action
		currentHandler.SetNext(httpNatsPublishHandler)
		currentHandler = httpNatsPublishHandler
	}

	if action.Type == action_settings.ActionTypeFuncHash {
		funcHashHandler := new(FuncHashHandler)
		funcHashHandler.ActionSettings = action
		currentHandler.SetNext(funcHashHandler)
		currentHandler = funcHashHandler
	}

	if action.Type == action_settings.ActionTypeFuncSignature {
		funcSignHandler := new(FuncSignatureHandler)
		funcSignHandler.ActionSettings = action
		currentHandler.SetNext(funcSignHandler)
		currentHandler = funcSignHandler
	}

	if action.Type == action_settings.ActionTypeFuncVarContext {
		funcVarHandler := new(FuncVarContextHandler)
		funcVarHandler.ActionSettings = action
		currentHandler.SetNext(funcVarHandler)
		currentHandler = funcVarHandler
	}

	if action.Type == action_settings.ActionTypeFuncStringConcatenate {
		funcStringConcateHandler := new(FuncStringConcatenateHandler)
		funcStringConcateHandler.ActionSettings = action
		currentHandler.SetNext(funcStringConcateHandler)
		currentHandler = funcStringConcateHandler
	}

	if action.Type == action_settings.ActionTypeFuncGeneral {
		funcGeneralHandler := new(FuncGeneralHandler)
		funcGeneralHandler.ActionSettings = action
		currentHandler.SetNext(funcGeneralHandler)
		currentHandler = funcGeneralHandler
	}

	if action.Type == action_settings.ActionTypeObjectStorage && action.ObjectStorage != nil {
		h := &ObjectStorageHandler{Action: action}
		if conn := settings.Connections.StorageByID(action.ObjectStorage.ConnectionID); conn != nil {
			h.Store = conn.Client
		}
		currentHandler.SetNext(h)
		currentHandler = h
	}

	if action.Type == action_settings.ActionTypeKafkaProducer {
		kafkaProducerHandler := new(KafkaProducerHandler)
		kafkaProducerHandler.ActionSettings = action
		currentHandler.SetNext(kafkaProducerHandler)
		currentHandler = kafkaProducerHandler
	}

	if action.Type == action_settings.ActionTypeDynamoDb {
		dynamoDbHandler := new(DynamoDbHandler)
		dynamoDbHandler.ActionSettings = action

		if action.DynamoDb != nil {
			tableConn, _ := connections.GetDynamoDbTableConnection(action.DynamoDb.TableId)
			dynamoDbHandler.TableConnection = tableConn
			dynamoDbHandler.TableSettings, _ = manifest_cross_funcs.GetDynamoDbTableSettings(action.DynamoDb.TableId)
		}

		currentHandler.SetNext(dynamoDbHandler)
		currentHandler = dynamoDbHandler
	}

	if action.Trigger != nil && action.Trigger.After != nil {
		httpContractMapHandler := new(HttpContractMapHandler)

		contractMapId := action.Trigger.After.ContractMapId
		httpContractMapHandler.ContractMap = settings.Contract.GetContractById(contractMapId)
		httpContractMapHandler.ActionSettings = action

		currentHandler.SetNext(httpContractMapHandler)
		currentHandler = httpContractMapHandler
	}

	return currentHandler
}

func (chain *Chain) GetHandler(key string) Handler {
	return chain.MapHandle[key]
}

func (chain *Chain) GetChainKey(method string, route string) string {
	return fmt.Sprintf("%v_%v", method, route)
}
