package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"wrench/app"
	auth_jwt "wrench/app/auth/jwt"
	"wrench/app/cross_funcs"
	"wrench/app/manifest/api_settings"

	"github.com/golang-jwt/jwt/v4"
)

func JwksValidationAuthorization(tokenString string, roles []string, scopes []string, claims []string) bool {
	var rolesValid, scopesValid, claimsValid bool = true, true, true

	tokenSplitted := strings.Split(tokenString, ".")
	if len(tokenSplitted) != 3 {
		return false
	}
	tokenPayload := tokenSplitted[1]

	tokenPayloadMap := auth_jwt.ConvertJwtPayloadBase64ToJwtPaylodData(tokenPayload)
	if tokenPayloadMap == nil {
		return false
	}

	if len(roles) > 0 {
		rolesValid = rolesValidation(tokenPayloadMap, roles)
	}

	if len(scopes) > 0 {
		scopesValid = scopesVadalition(tokenPayloadMap, scopes)
	}

	if len(claims) > 0 {
		claimsValid = claimsValidation(tokenPayloadMap, claims)
	}

	return rolesValid && scopesValid && claimsValid
}

func rolesValidation(tokenPayloadMap map[string]interface{}, roles []string) bool {
	rolesParsed, ok := tokenPayloadMap["roles"].([]interface{})
	result := false

	if ok {
		rolesParsedLen := len(rolesParsed)
		rolesParsedString := make([]string, rolesParsedLen)
		if rolesParsedLen > 0 {
			for index, roleParsed := range rolesParsed {
				roleParsedStringValue, ok := roleParsed.(string)
				if ok {
					rolesParsedString[index] = roleParsedStringValue
				}
			}
		}

		for _, role := range roles {
			if !cross_funcs.ArrayStringContains(rolesParsedString, role) {
				app.LogWarning(fmt.Sprintf("Roles %v is required", role))
				return false
			}
		}

		result = true
	}
	return result
}

func scopesVadalition(tokenPayloadMap map[string]interface{}, scopes []string) bool {
	scopeParsed, ok := tokenPayloadMap["scope"].(string)
	result := true
	if ok {
		granted := strings.Fields(scopeParsed)
		for _, scope := range scopes {

			if !slices.Contains(granted, scope) {
				result = false
				app.LogWarning(fmt.Sprintf("scope %s is required", scope))
				break
			}
		}
	} else {
		result = false
	}

	return result
}

func claimsValidation(tokenPayloadMap map[string]interface{}, claims []string) bool {
	result := true

	for _, claim := range claims {
		claimName, claimValue, found := strings.Cut(claim, ":")
		if !found {
			return false
		}
		claimTokenValue, ok := tokenPayloadMap[claimName].(string)

		if !ok || claimTokenValue != claimValue {
			result = false
			app.LogWarning("Required JWT claim does not match")
			break
		}
	}

	return result
}

func JwksValidationAuthentication(ctx context.Context, tokenString string, authorizationSettings *api_settings.AuthorizationSettings) bool {
	interval := authorizationSettings.JwksRefreshIntervalInSeconds
	if interval < 0 {
		return false
	}
	verifier := issuerCache(authorizationSettings.JwksUrl)
	claims := &gatewayClaims{settings: authorizationSettings}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return verifier.lookup(ctx, t, refreshInterval(interval))
	}, jwt.WithValidMethods([]string{string(authorizationSettings.Algorithm)}))
	if err != nil {
		app.LogWarning("JWT validation failed")
		return false
	}
	return token.Valid
}

// Keep the clock tolerance local to this verifier. jwt.TimeFunc is process-wide.
type gatewayClaims struct {
	jwt.MapClaims
	settings *api_settings.AuthorizationSettings
}

func (c *gatewayClaims) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &c.MapClaims)
}

func (c *gatewayClaims) Valid() error {
	now := jwt.TimeFunc().Unix()
	skew := int64(c.settings.ClockSkewInSeconds)
	_, hasExp := c.MapClaims["exp"]
	if !c.VerifyExpiresAt(now-skew, hasExp || c.settings.RequireExpiration) ||
		!c.VerifyNotBefore(now+skew, false) || !c.VerifyIssuedAt(now+skew, false) {
		return errors.New("invalid JWT time claims")
	}
	if c.settings.Issuer != "" && !c.VerifyIssuer(c.settings.Issuer, true) {
		return errors.New("invalid JWT issuer")
	}
	if c.settings.Audiences != nil {
		for _, audience := range c.settings.Audiences {
			if c.VerifyAudience(audience, true) {
				return nil
			}
		}
		return errors.New("invalid JWT audience")
	}
	return nil
}
