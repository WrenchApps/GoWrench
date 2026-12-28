package startup

import (
	"encoding/json"
	"net/http"
	"wrench/app"
	"wrench/app/cross_validation"
	"wrench/app/manifest/application_settings"
	"wrench/app/startup/connections"
	keys_load "wrench/app/startup/keys"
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
	result.AddErrors(token_credentials.CurrentErrors())
	result.AddErrors(connections.ErrorLoadConnections)
	result.AddErrors(keys_load.ErrorLoadKeys)

	w.Header().Set("Content-Type", "application/json")
	if result.IsSuccess() {
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
		return
	}
	for _, err := range result.GetErrors() {
		app.LogError2(err, nil)
	}
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]any{"status": "unhealthy", "errors": result.GetErrors()})
}
