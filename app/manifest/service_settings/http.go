package service_settings

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type BodyLimits struct {
	MaxRequestBodySize  int64 `yaml:"maxRequestBodySize,omitempty"`
	MaxResponseBodySize int64 `yaml:"maxResponseBodySize,omitempty"`
}

type HTTPSettings struct {
	BodyLimits        `yaml:",inline"`
	ReadHeaderTimeout time.Duration `yaml:"readHeaderTimeout,omitempty"`
	ReadTimeout       time.Duration `yaml:"readTimeout,omitempty"`
	WriteTimeout      time.Duration `yaml:"writeTimeout,omitempty"`
	IdleTimeout       time.Duration `yaml:"idleTimeout,omitempty"`
	RequestTimeout    time.Duration `yaml:"requestTimeout,omitempty"`
}

func (s *HTTPSettings) UnmarshalYAML(node *yaml.Node) error {
	var fields map[string]string
	if err := node.Decode(&fields); err != nil {
		return err
	}
	for _, d := range []struct {
		name   string
		target *time.Duration
	}{
		{"readHeaderTimeout", &s.ReadHeaderTimeout},
		{"readTimeout", &s.ReadTimeout},
		{"writeTimeout", &s.WriteTimeout},
		{"idleTimeout", &s.IdleTimeout},
		{"requestTimeout", &s.RequestTimeout},
	} {
		if raw, ok := fields[d.name]; ok {
			value, err := time.ParseDuration(raw)
			if err != nil || value <= 0 {
				return fmt.Errorf("service.http.%s must be a positive duration", d.name)
			}
			*d.target = value
			delete(fields, d.name)
		}
	}
	return s.BodyLimits.parse(fields, "service.http")
}

func (b *BodyLimits) UnmarshalYAML(node *yaml.Node) error {
	var fields map[string]string
	if err := node.Decode(&fields); err != nil {
		return err
	}
	return b.parse(fields, "api.endpoints.http")
}

func (b *BodyLimits) parse(fields map[string]string, path string) error {
	for field, raw := range fields {
		split := strings.IndexFunc(raw, func(r rune) bool { return r < '0' || r > '9' })
		if split < 0 {
			split = len(raw)
		}
		scale := map[string]int64{"": 1, "B": 1, "KB": 1000, "MB": 1000000, "GB": 1000000000, "KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30}[raw[split:]]
		n, err := strconv.ParseInt(raw[:split], 10, 64)
		// Leave room for the extra byte used to distinguish exact and excessive responses.
		if err != nil || scale == 0 || n <= 0 || n > (math.MaxInt64-1)/scale {
			return fmt.Errorf("%s.%s must be a positive byte size", path, field)
		}
		switch field {
		case "maxRequestBodySize":
			b.MaxRequestBodySize = n * scale
		case "maxResponseBodySize":
			b.MaxResponseBodySize = n * scale
		default:
			return fmt.Errorf("unknown field %s.%s", path, field)
		}
	}
	return nil
}

func (s *ServiceSettings) HTTPFor(local *BodyLimits) HTTPSettings {
	var result HTTPSettings
	if s != nil && s.HTTP != nil {
		result = *s.HTTP
	}
	if local != nil {
		if local.MaxRequestBodySize > 0 {
			result.MaxRequestBodySize = local.MaxRequestBodySize
		}
		if local.MaxResponseBodySize > 0 {
			result.MaxResponseBodySize = local.MaxResponseBodySize
		}
	}
	return result
}
