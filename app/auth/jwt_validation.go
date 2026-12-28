package auth

import (
	"context"
	"fmt"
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
		for _, scope := range scopes {

			if !strings.Contains(scopeParsed, scope) {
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
		claimSplitted := strings.Split(claim, ":")
		claimName := claimSplitted[0]
		claimValue := claimSplitted[1]
		claimTokenValue, ok := tokenPayloadMap[claimName].(string)

		if !ok || claimTokenValue != claimValue {
			result = false
			app.LogWarning(fmt.Sprintf("claim %s with value %s is required", claimName, claimValue))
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
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		return verifier.lookup(ctx, t, refreshInterval(interval))
	})
	if err != nil {
		app.LogWarning("JWT validation failed")
		return false
	}
	return token.Valid
}
