package contexts_test

import (
	"net/http/httptest"
	"testing"
	"wrench/app/contexts"
	api "wrench/app/manifest/api_settings"
)

func TestExpressionSources(t *testing.T) {
	r := httptest.NewRequest("GET", "/orders/42/items?limit=3", nil)
	r.Header.Set("X-Order", "first")
	w := &contexts.WrenchContext{Request: r, Endpoint: &api.EndpointSettings{Route: "/orders/{id}/items"}}
	b := &contexts.BodyContext{HttpStatusCode: 203}
	b.SetBody([]byte(`{"customer":{"id":0},"enabled":false,"empty":"","none":null}`))
	b.SetBodyPreserved("prior", []byte(`{"code":"previous"}`))
	for expr, want := range map[string]any{
		"{{wrenchContext.request.headers.x-order}}": "first", "{{wrenchContext.request.uri.params.id}}": "42",
		"{{wrenchContext.request.uri}}": r.RequestURI, "{{wrenchContext.response.httpStatusCode}}": "203",
		"{{bodyContext.actions.prior.code}}": "previous", "{{none}}??{{customer.id}}??other": float64(0),
		"{{missing}}???{{empty}}???{{enabled}}": false, "{{empty}}??other": "", "{{empty}}???other": "other",
		"{{missing}}??{{bodyContext.actions.prior.code}}": "previous", "{{none}}???{{wrenchContext.request.headers.X-Order}}": "first",
	} {
		if got := contexts.GetCalculatedValue(expr, w, b, nil); got != want {
			t.Errorf("%s got %#v want %#v", expr, got, want)
		}
	}
}
