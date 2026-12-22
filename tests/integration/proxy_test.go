package integration_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyMethods(t *testing.T) {
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || r.Header.Get("Order") != "42" || r.Header.Get("X-Private") != "" {
			t.Errorf("unexpected forwarded headers or body error %v", err)
		}
		w.Header().Set("X-Upstream", "yes")
		fmt.Fprintf(w, "%s %s %s", r.Method, r.RequestURI, body)
	}))
	defer dest.Close()
	cfg := parse(t, fmt.Sprintf(`service:
  name: proxy
  version: "1"
  configs: {httpHeadersPrefixPropagation: "x-forward-"}
api:
  endpoints:
    - {route: /proxy, isProxy: true, actionId: proxy}
    - {route: "/orders/{id}/detail", method: get, actionId: direct}
actions:
  - id: proxy
    type: httpRequest
    http:
      request: {url: "%s/base"}
      response: {mapResponseHeaders: ["X-Upstream:X-Result"]}
  - id: direct
    type: httpRequest
    http:
      request: {url: "%s/items/{{wrenchContext.request.uri.params.id}}", method: get}
      response: {mapResponseHeaders: ["X-Upstream:X-Result"]}`, dest.URL, dest.URL))
	h := router(t, install(t, cfg))
	const suffix = "/items/42?tag=a&tag=b&q=two%20words"
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "dynamic"} {
		t.Run(method, func(t *testing.T) {
			path, target := "/proxy"+suffix, "/base"+suffix
			if method == "dynamic" {
				method = "GET"
				path = "/orders/42/detail"
				target = "/items/42"
			}
			r := httptest.NewRequest(method, path, strings.NewReader("payload"))
			r.Header.Set("X-Forward-Order", "42")
			r.Header.Set("X-Private", "local")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 200 || w.Header().Get("X-Result") != "yes" || w.Body.String() != method+" "+target+" payload" {
				t.Errorf("got %d %s %v", w.Code, w.Body, w.Header())
			}
		})
	}
}
