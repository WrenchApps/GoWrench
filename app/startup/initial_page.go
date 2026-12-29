package startup

import (
	"encoding/json"
	"net/http"
	"wrench/app/cross_validation"
	"wrench/app/manifest/application_settings"
	"wrench/app/startup/connections"
	keys_load "wrench/app/startup/keys"
	"wrench/app/startup/tls_load"
	"wrench/app/startup/token_credentials"
)

type InitialPage struct {
	Html string
}

func (page *InitialPage) Append(text string) {
	html := page.Html + "<p>" + text + "</p>"
	page.Html = html
}

func (page *InitialPage) WriteInitialPage(w http.ResponseWriter, r *http.Request) {
	htmlFirst := "<!DOCTYPE html><html><head><title>Initial Page</title></head><body>" + page.Html + "</body></html>"
	w.Write([]byte(htmlFirst))
}

func (page *InitialPage) HealthCheckEndpoint(w http.ResponseWriter, r *http.Request) {
	result := application_settings.ApplicationSettingsStatic.Valid()
	result.Append(cross_validation.Valid())
	// Never publish or log dependency errors from a public probe.
	var categories []string
	if result.HasError() {
		categories = append(categories, "configuration")
	}
	if len(token_credentials.CurrentErrors()) > 0 {
		categories = append(categories, "credentials")
	}
	if len(connections.ErrorLoadConnections) > 0 {
		categories = append(categories, "connections")
	}
	if len(keys_load.ErrorLoadKeys) > 0 {
		categories = append(categories, "keys")
	}
	if len(tls_load.ErrorLoadTls) > 0 {
		categories = append(categories, "tls")
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if len(categories) == 0 {
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
		return
	}
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]any{"status": "unhealthy", "errors": categories})
}
