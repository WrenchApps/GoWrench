package application_settings

import (
	"strings"
	"wrench/app/manifest/api_settings"
	"wrench/app/manifest/validation"
)

// ValidateIdempScopes runs after merging so every endpoint using a claim is authenticated.
func (c *ApplicationSettings) ValidateIdempScopes() validation.ValidateResult {
	var r validation.ValidateResult
	for _, s := range c.Idemps {
		if s == nil || s.Scope == nil {
			continue
		}
		r.Append(s.ValidateScope())
		if c.Api == nil || !strings.HasPrefix(*s.Scope, "{{wrenchContext.request.token.claims.") {
			continue
		}
		for _, ep := range c.Api.Endpoints {
			if ep.IdempId == s.Id && (ep.EnableAnonymous || c.Api.Authorization == nil || c.Api.Authorization.Type != api_settings.JWKSAuthorizationType) {
				r.AddError("idemps[" + s.Id + "].scope requires JWKS authentication on " + ep.Route)
			}
		}
	}
	return r
}
