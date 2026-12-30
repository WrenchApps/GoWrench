package application_settings

import (
	"fmt"
	"maps"
	"slices"
	"wrench/app/manifest/validation"
)

// Resolve all branches after merging manifests, including those a request may skip.
func (s *ApplicationSettings) ValidateFlows() validation.ValidateResult {
	result := s.validateFlowReferences()
	if s.Api != nil {
		for _, ep := range s.Api.Endpoints {
			if ep.Flow != nil {
				result.Append(ep.Valid())
			}
		}
	}
	return result
}

func (s *ApplicationSettings) validateFlowReferences() validation.ValidateResult {
	var result validation.ValidateResult
	if s.Api == nil {
		return result
	}
	for _, ep := range s.Api.Endpoints {
		if ep.Flow == nil {
			continue
		}

		for i, step := range ep.Flow {
			check := func(ids []string) {
				for _, id := range ids {
					if _, err := s.GetActionById(id); id == "" || err != nil {
						result.AddError(fmt.Sprintf("api.endpoints[%s].flow[%d]: unknown actionId %q", ep.Route, i, id))
					}
				}
			}
			if step.ActionID != "" {
				check([]string{step.ActionID})
			}
			check(step.Parallel)
			check(step.Then)
			check(step.Else)
			check(step.Default)
			for _, k := range slices.Sorted(maps.Keys(step.Cases)) {
				check(step.Cases[k])
			}
		}
	}
	return result
}
