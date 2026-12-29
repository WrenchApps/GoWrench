package application_settings

import (
	"fmt"
	"wrench/app/manifest/action_settings"
	"wrench/app/manifest/validation"
)

func (s *ApplicationSettings) ValidateCircuitBreakers() validation.ValidateResult {
	var result validation.ValidateResult
	for _, a := range s.Actions {
		if a == nil || a.Http == nil || a.Http.Request == nil || a.Http.Request.CircuitBreaker == nil {
			continue
		}
		if a.Type != action_settings.ActionTypeHttpRequest {
			result.AddError(fmt.Sprintf("actions[%s].http.request.circuitBreaker requires httpRequest", a.Id))
		}
		for _, msg := range a.Http.Request.CircuitBreaker.Valid().GetErrors() {
			result.AddError(fmt.Sprintf("actions[%s].%s", a.Id, msg))
		}
	}
	return result
}
