package integration_test

import (
	"net/http/httptest"
	"testing"
	"wrench/app/contexts"
	"wrench/app/json_map"
)

func BenchmarkHealth(b *testing.B) {
	h := router(b, loadExample(b, "flow"))
	r := httptest.NewRequest("GET", "/hc", nil)
	b.ResetTimer()
	for b.Loop() {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			b.Fatal(w.Code)
		}
	}
}

func BenchmarkExpressions(b *testing.B) {
	data := []byte(`{"order":{"id":3,"amount":12,"unit":"USD","name":"fixture"},"ok":true}`)
	for b.Loop() {
		var body contexts.BodyContext
		body.SetBody(data)
		for _, field := range []string{"order.id", "order.amount", "order.unit", "order.name", "ok"} {
			if contexts.GetValueBodyContext("bodyContext."+field, &body) == nil {
				b.Fatal(field)
			}
		}
	}
}

func BenchmarkLookup(b *testing.B) {
	data := map[string]any{"order": map[string]any{"id": 3}}
	for b.Loop() {
		if v, _ := json_map.GetValue(data, "order.id", false); v != 3 {
			b.Fatal(v)
		}
	}
}
