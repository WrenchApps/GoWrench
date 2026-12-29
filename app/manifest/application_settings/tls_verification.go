package application_settings

import (
	"fmt"
	"strings"
	"wrench/app/manifest/validation"
)

func (s *ApplicationSettings) InsecureTLSFields() []string {
	var fields []string
	for _, a := range s.Actions {
		if a != nil && a.Http != nil && a.Http.Request != nil && a.Http.Request.Insecure {
			fields = append(fields, fmt.Sprintf("actions[%s].http.request.insecure", a.Id))
		}
	}
	for _, c := range s.TokenCredentials {
		if c != nil && c.Insecure {
			fields = append(fields, fmt.Sprintf("tokenCredentials[%s].insecure", c.Id))
		}
	}
	return fields
}

func (s *ApplicationSettings) ValidateTLSVerification() validation.ValidateResult {
	var result validation.ValidateResult
	if s.Service != nil && s.Service.RequireTLSVerification {
		if otel := s.Service.Otel; otel != nil && otel.Enable {
			origin, err := otel.CollectorOrigin()
			if err != nil || !strings.HasPrefix(origin, "https://") {
				result.AddError("service.otel.collectorUrl must use HTTPS when service.requireTLSVerification is enabled")
			}
		}
		for _, field := range s.InsecureTLSFields() {
			result.AddError(field + " must be false when service.requireTLSVerification is enabled")
		}
	}
	return result
}
