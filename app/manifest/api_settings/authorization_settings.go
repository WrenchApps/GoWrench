package api_settings

import (
	"strings"
	"wrench/app/manifest/types"
	"wrench/app/manifest/validation"
)

type AuthorizationSettings struct {
	Issuer                       string            `yaml:"issuer"`
	Audiences                    []string          `yaml:"audiences"`
	RequireExpiration            bool              `yaml:"requireExpiration"`
	ClockSkewInSeconds           int32             `yaml:"clockSkewInSeconds"`
	Type                         AuthorizationType `yaml:"type"`
	JwksUrl                      string            `yaml:"jwksUrl"`
	JwksRefreshIntervalInSeconds int32             `yaml:"jwksRefreshIntervalInSeconds"`
	Algorithm                    types.HashAlg     `yaml:"algorithm"`
	Kid                          string            `yaml:"kid"`
	Key                          string            `yaml:"key"`
	SignatureRef                 string            `yaml:"signatureRef"`
	ConcatenateFields            []string          `yaml:"concatenateFields"`
}

type AuthorizationType string

const (
	JWKSAuthorizationType AuthorizationType = "jwks"
	HMACAuthorizationType AuthorizationType = "hmac"
)

func (setting AuthorizationSettings) Valid() validation.ValidateResult {
	var result validation.ValidateResult
	if setting.Type != JWKSAuthorizationType && (setting.Issuer != "" || setting.Audiences != nil || setting.RequireExpiration || setting.ClockSkewInSeconds != 0) {
		result.AddError("api.authorization issuer, audiences, requireExpiration and clockSkewInSeconds require jwks")
	}
	if setting.JwksRefreshIntervalInSeconds < 0 || setting.JwksRefreshIntervalInSeconds != 0 && setting.Type != JWKSAuthorizationType {
		result.AddError("api.authorization.jwksRefreshIntervalInSeconds requires jwks and a non-negative interval")
	}

	if setting.Type == JWKSAuthorizationType {
		if setting.JwksUrl == "" {
			result.AddError("api.authorization.jwksUrl is required when type is jwks")
		}

		if setting.Algorithm == "" {
			result.AddError("api.authorization.algorithm is required when type is jwks")
		} else {
			switch setting.Algorithm {
			case "RS256", "RS384", "RS512", "PS256", "PS384", "PS512", "ES256", "ES384", "ES512", "EdDSA":
			default:
				result.AddError("api.authorization.algorithm must be a supported asymmetric JWT algorithm")
			}
		}
		if setting.ClockSkewInSeconds < 0 || setting.ClockSkewInSeconds > 300 {
			result.AddError("api.authorization.clockSkewInSeconds must be between 0 and 300")
		}
		if setting.Audiences != nil && len(setting.Audiences) == 0 {
			result.AddError("api.authorization.audiences cannot be empty")
		}
		for _, audience := range setting.Audiences {
			if strings.TrimSpace(audience) == "" {
				result.AddError("api.authorization.audiences cannot contain blank values")
			}
		}
	}

	if setting.Type == HMACAuthorizationType {
		if setting.Algorithm == "" {
			result.AddError("api.authorization.algorithm is required when type is hmac")
		}

		if setting.Key == "" {
			result.AddError("api.authorization.key is required when type is hmac")
		}

		if setting.SignatureRef == "" {
			result.AddError("api.authorization.signatureRef is required when type is hmac")
		}

		if len(setting.ConcatenateFields) == 0 {
			result.AddError("api.authorization.concatenateFields is required when type is hmac")
		}
	}

	if setting.Type != JWKSAuthorizationType &&
		setting.Type != HMACAuthorizationType {
		result.AddError("api.authorization.type should be a valid type (jwks or hmac)")
	}

	return result
}
