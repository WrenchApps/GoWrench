package application_settings

import (
	"fmt"
	"strings"
	"wrench/app/manifest/expressions"
	"wrench/app/manifest/validation"
)

// Validate action expression slots, never static mock payloads or arbitrary YAML strings.
func (s *ApplicationSettings) ValidateActionExpressions() validation.ValidateResult {
	var result validation.ValidateResult
	for _, a := range s.Actions {
		if a == nil {
			continue
		}
		check := func(field, value string) {
			if err := expressions.Validate(value); err != nil {
				result.AddError(fmt.Sprintf("actions[%s].%s: %v", a.Id, field, err))
			}
		}
		if f := a.Func; f != nil {
			if command := string(f.Command); strings.Contains(command, "|") {
				if _, _, err := expressions.Parse(command); err != nil {
					result.AddError(fmt.Sprintf("actions[%s].func.command: %v", a.Id, err))
				}
			}
			for _, value := range f.Vars {
				check("func.vars", value)
			}
			for _, value := range f.Concatenate {
				check("func.concatenate", value)
			}
		}
		if a.Http != nil {
			if r := a.Http.Request; r != nil {
				for _, value := range r.Headers {
					check("http.request.headers", value)
				}
				for part := range strings.SplitSeq(r.Url, "/") {
					check("http.request.url", part)
				}
			}
			if m := a.Http.Mock; m != nil {
				check("http.mock.statusCode", m.StatusCode)
			}
		}
	}
	return result
}
