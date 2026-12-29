package otel_settings

import (
	"fmt"
	"net/url"
	"strings"
	"wrench/app/manifest/validation"
)

type OtelSettings struct {
	CollectorUrl        string            `yaml:"collectorUrl"`
	Enable              bool              `yaml:"enable"`
	TraceConsoleExport  bool              `yaml:"traceConsoleExport"`
	MetricConsoleExport bool              `yaml:"metricConsoleExport"`
	TraceTags           map[string]string `yaml:"traceTags"`
}

func (setting OtelSettings) Valid() validation.ValidateResult {
	var result validation.ValidateResult

	if setting.Enable {
		if _, err := setting.CollectorOrigin(); err != nil {
			result.AddError(err.Error())
		}
	}

	if len((setting.TraceTags)) > 0 {
		for tagKey, tagValue := range setting.TraceTags {
			if len(tagValue) == 0 {
				result.AddError(fmt.Sprintf("otel.tags %v should contain value", tagKey))
			}
		}
	}

	return result
}

// Bare authorities preserve the original OTLP/HTTP collector configuration.
func (setting OtelSettings) CollectorOrigin() (string, error) {
	raw := setting.CollectorUrl
	if raw == "" {
		return "", fmt.Errorf("otel.collectorUrl is required")
	}
	legacy := !strings.Contains(raw, "://")
	if legacy {
		raw = "//" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return "", fmt.Errorf("otel.collectorUrl must be an HTTP or HTTPS origin without credentials, path or query")
	}
	if legacy {
		u.Scheme = "http"
	} else if u.Scheme != "https" && u.Scheme != "http" {
		return "", fmt.Errorf("otel.collectorUrl must use HTTP or HTTPS")
	}
	u.Path = ""
	return u.String(), nil
}
