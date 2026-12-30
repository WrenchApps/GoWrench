package application_settings

import (
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"strings"
	"wrench/app/manifest/tls_settings"
	"wrench/app/manifest/validation"
)

func (s *ApplicationSettings) InsecureTLSFields() []string {
	var fields []string
	for _, a := range s.Actions {
		if a != nil && a.Http != nil && a.Http.Request != nil && a.Http.Request.Insecure {
			fields = append(fields, fmt.Sprintf("actions[%s].http.request.insecure", a.Id))
		}
	}
	for _, c := range s.TokenCredentials {
		if c != nil && c.Insecure {
			fields = append(fields, fmt.Sprintf("tokenCredentials[%s].insecure", c.Id))
		}
	}
	return fields
}

func (s *ApplicationSettings) ValidateTLSVerification() validation.ValidateResult {
	var result validation.ValidateResult
	if _, err := s.ClientCAPool(); err != nil {
		result.AddError(err.Error())
	}
	if s.Service != nil && s.Service.RequireTLSVerification {
		if otel := s.Service.Otel; otel != nil && otel.Enable {
			origin, err := otel.CollectorOrigin()
			if err != nil || !strings.HasPrefix(origin, "https://") {
				result.AddError("service.otel.collectorUrl must use HTTPS when service.requireTLSVerification is enabled")
			}
		}
		for _, field := range s.InsecureTLSFields() {
			result.AddError(field + " must be false when service.requireTLSVerification is enabled")
		}
	}
	return result
}

// ClientCAPool only trusts client certificates issued by the configured CAs.
// Never use the outbound RootCAs, which can include the system trust store.
func (s *ApplicationSettings) ClientCAPool() (*x509.CertPool, error) {
	if s.Api == nil || s.Api.MTLS == nil {
		return nil, nil
	}
	id := s.Api.MTLS.TLSID
	if id == "" {
		return nil, fmt.Errorf("api.mtls.tlsId is required")
	}
	var selected *tls_settings.TlsSettings
	for _, entry := range s.Tls {
		if entry != nil && entry.Id == id {
			if selected != nil {
				return nil, fmt.Errorf("api.mtls.tlsId %q is ambiguous", id)
			}
			selected = entry
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("api.mtls.tlsId %q not found", id)
	}
	if result := selected.Valid(); result.HasError() {
		return nil, fmt.Errorf("api.mtls: %s", strings.Join(result.GetErrors(), ", "))
	}
	if err := s.validateClientKey(selected.KeyId, id); err != nil {
		return nil, err
	}
	ca, err := base64.StdEncoding.DecodeString(selected.CaBase64)
	pool := x509.NewCertPool()
	if err != nil || !pool.AppendCertsFromPEM(ca) {
		return nil, fmt.Errorf("tls[%s].caBase64 must contain a base64-encoded PEM client CA bundle", id)
	}
	return pool, nil
}

func (s *ApplicationSettings) validateClientKey(keyID, id string) error {
	keyCount := 0
	for _, key := range s.Keys {
		if key != nil && key.Id == keyID {
			keyCount++
		}
	}
	if keyCount != 1 {
		return fmt.Errorf("tls[%s].keyId must reference exactly one key", id)
	}
	return nil
}
