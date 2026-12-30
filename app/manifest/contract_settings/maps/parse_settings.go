package maps

import (
	"strings"
	"wrench/app/manifest/validation"
)

type ParseSettings struct {
	WhenEquals []string `yaml:"whenEquals"`
	ToArray    []string `yaml:"toArray"`
	ToMap      []string `yaml:"toMap"`
	ToDate     []string `yaml:"toDate"`
}

func (setting ParseSettings) Valid() validation.ValidateResult {
	var result validation.ValidateResult

	if len(setting.WhenEquals) == 0 &&
		len(setting.ToArray) == 0 &&
		len(setting.ToMap) == 0 &&
		len(setting.ToDate) == 0 {
		result.AddError("contract.maps.parse should configure whenEquals, toArray, ToMap or ToDate")
	}

	for _, expr := range setting.WhenEquals {
		left, _, found := strings.Cut(strings.TrimSuffix(strings.TrimPrefix(expr, "{{"), "}}"), ":")
		path := strings.TrimPrefix(left, "bodyContext.")
		if !found || !strings.HasPrefix(expr, "{{") || !strings.HasSuffix(expr, "}}") || strings.LastIndex(path, ".") <= 0 {
			result.AddError("contract.maps.parse.whenEquals requires {{field.match:replacement}}")
		}
	}
	return result
}
