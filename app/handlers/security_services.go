package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"wrench/app/contexts"
	"wrench/app/manifest/security"
)

const decisionContentType = "Content-Type"

var decisionClient = &http.Client{
	Timeout:       3 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func readDecision(client *http.Client, req *http.Request, target any) bool {
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false
	}
	const maxBytes = 64 << 10
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	return err == nil && len(body) <= maxBytes && json.Unmarshal(body, target) == nil
}

func checkServices(client *http.Client, p *security.Rule, w *contexts.WrenchContext, b *contexts.BodyContext) int {
	if p.Introspection == nil && p.Authorization == "" && p.WAF == "" {
		return 0
	}
	r := w.Request
	input := map[string]any{"method": r.Method, "path": r.URL.Path, "clientIp": w.ClientIP, "consumerId": w.ConsumerID}
	if a := p.Introspection; a != nil {
		if status := introspect(client, r, a, input); status != 0 {
			return status
		}
	}
	for _, service := range []struct {
		url     string
		inspect bool
	}{{p.Authorization, false}, {p.WAF, true}} {
		if service.url == "" {
			continue
		}
		if service.inspect {
			input["bodyBase64"] = b.GetCurrentBody()
			input["rawQuery"] = r.URL.RawQuery
			input["contentType"] = r.Header.Get(decisionContentType)
		}
		if status := requestDecision(client, r, service.url, input); status != 0 {
			return status
		}
	}
	return 0
}

func introspect(client *http.Client, r *http.Request, a *security.Introspection, input map[string]any) int {
	fields := strings.Fields(singleHeader(r.Header, "Authorization"))
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return 401
	}
	data := url.Values{"token": {fields[1]}}
	req, err := http.NewRequestWithContext(r.Context(), "POST", a.URL, strings.NewReader(data.Encode()))
	if err != nil {
		return 503
	}
	req.Header.Set(decisionContentType, "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(a.ClientID), url.QueryEscape(a.Secret))
	var token struct {
		Active     *bool
		Scope, Sub string
	}
	if !readDecision(client, req, &token) || token.Active == nil {
		return 503
	}
	if !*token.Active {
		return 401
	}
	if !security.HasScopes(strings.Fields(token.Scope), a.Scopes) {
		return 403
	}
	input["subject"] = token.Sub
	input["scopes"] = strings.Fields(token.Scope)
	return 0
}

func requestDecision(client *http.Client, r *http.Request, endpoint string, input map[string]any) int {
	payload, err := json.Marshal(map[string]any{"input": input})
	if err != nil {
		return 503
	}
	req, err := http.NewRequestWithContext(r.Context(), "POST", endpoint, bytes.NewReader(payload))
	if err != nil {
		return 503
	}
	req.Header.Set(decisionContentType, "application/json")
	var reply struct{ Result *bool }
	if !readDecision(client, req, &reply) || reply.Result == nil {
		return 503
	}
	if !*reply.Result {
		return 403
	}
	return 0
}
