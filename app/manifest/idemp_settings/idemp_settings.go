package idemp_settings

import (
	"fmt"
	"regexp"
	"strings"
	"wrench/app/manifest/validation"

	"gopkg.in/yaml.v3"
)

type IdempSettings struct {
	Id                        string  `yaml:"id"`
	RedisConnectionId         string  `yaml:"redisConnectionId"`
	Key                       string  `yaml:"key"`
	Scope                     *string `yaml:"scope"`
	TtlInSeconds              int     `yaml:"ttlInSeconds"`
	UnknownResultTtlInSeconds int32   `yaml:"unknownResultTtlInSeconds"`
}

// An explicit null must not silently select the legacy, unscoped cache.
func (s *IdempSettings) UnmarshalYAML(node *yaml.Node) error {
	type plain IdempSettings
	if err := node.Decode((*plain)(s)); err != nil {
		return err
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == "scope" && node.Content[i+1].ShortTag() == "!!null" {
			return fmt.Errorf("idemps[%s].scope cannot be null", s.Id)
		}
	}
	return nil
}

func (setting *IdempSettings) GetId() string {
	return setting.Id
}

func (setting *IdempSettings) Valid() validation.ValidateResult {
	var result validation.ValidateResult

	if len(setting.Id) == 0 {
		result.AddError("idemp.id is required")
	}

	if len(setting.RedisConnectionId) == 0 {
		result.AddError("idemp.redisConnectionId is required")
	}

	if len(setting.Key) == 0 {
		result.AddError("idemp.key is required")
	}

	if setting.TtlInSeconds < 60 {
		result.AddError("idemp.ttlInSeconds should be greater than 59")
	}

	if setting.UnknownResultTtlInSeconds < 0 {
		result.AddError("idemp.unknownResultTtlInSeconds must be non-negative for " + setting.Id)
	}
	result.Append(setting.ValidateScope())
	return result
}

var scopeSource = regexp.MustCompile(`^\{\{wrenchContext\.request\.(headers\.[a-zA-Z0-9_-]+|token\.claims\.[a-zA-Z0-9_.-]+)\}\}$`)

func (s *IdempSettings) ValidateScope() validation.ValidateResult {
	var r validation.ValidateResult
	if s.Scope == nil {
		return r
	}
	if !scopeSource.MatchString(*s.Scope) {
		r.AddError("idemps[" + s.Id + "].scope requires a request header or token claim expression")
	}
	if strings.TrimSpace(s.Key) == "" {
		r.AddError("idemps[" + s.Id + "].key is required with scope")
	}
	return r
}
