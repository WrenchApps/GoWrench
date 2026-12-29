package http_settings

import (
	"gopkg.in/yaml.v3"
	"time"
	"wrench/app/manifest/validation"
)

type CircuitBreaker struct {
	Enabled          bool          `yaml:"enabled"`
	FailureThreshold int           `yaml:"failureThreshold"`
	OpenTimeout      time.Duration `yaml:"openTimeout"`
	HalfOpenRequests int           `yaml:"halfOpenRequests"`
}

func (c *CircuitBreaker) UnmarshalYAML(node *yaml.Node) error {
	type config CircuitBreaker
	defaults := config{FailureThreshold: 5, OpenTimeout: 30 * time.Second, HalfOpenRequests: 2}
	if err := node.Decode(&defaults); err != nil {
		return err
	}
	*c = CircuitBreaker(defaults)
	return nil
}

func (c CircuitBreaker) Valid() validation.ValidateResult {
	var r validation.ValidateResult
	if c.FailureThreshold <= 0 {
		r.AddError("http.request.circuitBreaker.failureThreshold must be positive")
	}
	if c.OpenTimeout <= 0 {
		r.AddError("http.request.circuitBreaker.openTimeout must be a positive duration")
	}
	if c.HalfOpenRequests <= 0 {
		r.AddError("http.request.circuitBreaker.halfOpenRequests must be positive")
	}
	return r
}
