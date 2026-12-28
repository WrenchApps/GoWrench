package cross_validation

import (
	"fmt"
	"wrench/app/manifest/application_settings"
	"wrench/app/manifest/validation"
)

func Valid() validation.ValidateResult {
	appSetting := application_settings.ApplicationSettingsStatic

	var result validation.ValidateResult

	result.Append(appSetting.StorageReferences())
	result.Append(httpRequestCrossValidation(appSetting))
	result.Append(kafkaProducerCronsValidation(appSetting))
	result.Append(idempCrossValidation(appSetting))
	result.Append(rateLimitCrossValidation(appSetting))
	result.Append(endpointSettingsCrossValidation(appSetting))
	result.Append(dynamodbCrossValidation(appSetting))
	result.Append(keyCrossValidation(appSetting))
	result.Append(tlsCrossValidation(appSetting))
	result.Append(tokenCredentialsCrossValidation(appSetting))

	if len(appSetting.Actions) > 0 {
		hasIds := toHasIdSlice(appSetting.Actions)
		duplicateIds := duplicateIdsValid(hasIds)

		for _, id := range duplicateIds {
			result.AddError(fmt.Sprintf("actions.id %v duplicated", id))
		}
	}

	if appSetting.Connections != nil && len(appSetting.Connections.Nats) > 0 {
		hasIds := toHasIdSlice(appSetting.Connections.Nats)
		duplicateIds := duplicateIdsValid(hasIds)

		for _, id := range duplicateIds {
			result.AddError(fmt.Sprintf("connections.nats.id %v duplicated", id))
		}
	}

	if appSetting.Connections != nil && len(appSetting.Connections.Kafka) > 0 {
		hasIds := toHasIdSlice(appSetting.Connections.Kafka)
		duplicateIds := duplicateIdsValid(hasIds)

		for _, id := range duplicateIds {
			result.AddError(fmt.Sprintf("connections.kafka.id %v duplicated", id))
		}

	}

	if appSetting.Connections != nil && len(appSetting.Connections.Redis) > 0 {
		hasIds := toHasIdSlice(appSetting.Connections.Redis)
		duplicateIds := duplicateIdsValid(hasIds)

		for _, id := range duplicateIds {
			result.AddError(fmt.Sprintf("connections.redis.id %v duplicated", id))
		}

	}

	return result
}
