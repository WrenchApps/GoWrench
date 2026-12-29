package application_settings

import (
	"fmt"
	"wrench/app/manifest/action_settings"
	"wrench/app/manifest/validation"
)

func (s *ApplicationSettings) ValidateStreaming() validation.ValidateResult {
	var result validation.ValidateResult
	if s.Api == nil {
		return result
	}
	for _, ep := range s.Api.Endpoints {
		if !ep.StreamResponse {
			continue
		}
		field := fmt.Sprintf("api.endpoints[%s].streamResponse", ep.Route)
		a, err := s.GetActionById(ep.ActionID)
		if !ep.IsProxy || ep.ActionID == "" || len(ep.FlowActionID) > 0 || err != nil || a.Type != action_settings.ActionTypeHttpRequest || a.Http == nil || a.Http.Request == nil {
			result.AddError(field + " requires a proxy with one httpRequest actionId")
			continue
		}
		if ep.IdempId != "" || a.Trigger != nil || a.Body != nil {
			result.AddError(field + " cannot be used with idempotency, triggers or body settings")
		}
		if s.Service.HTTPFor(ep.HTTP).MaxResponseBodySize > 0 {
			result.AddError(field + " cannot be used with maxResponseBodySize")
		}
		if s.Service != nil && s.Service.Otel != nil && len(s.Service.Otel.TraceTags) > 0 {
			result.AddError(field + " cannot be used with traceTags")
		}
	}
	return result
}
