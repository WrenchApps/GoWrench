package integration_test

import (
	"net/http/httptest"
	"testing"
)

// Includes the in-memory HTTP request and recorder, excludes YAML and router setup.
func BenchmarkAPI(b *testing.B) {
	for _, example := range []string{"hello", "flow"} {
		b.Run(example, func(b *testing.B) {
			h := router(b, loadExample(b, example))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				w := httptest.NewRecorder()
				h.ServeHTTP(w, httptest.NewRequest("GET", "/hello", nil))
				if w.Code != 200 || w.Body.Len() == 0 {
					b.Fatalf("unexpected response %d", w.Code)
				}
			}
		})
	}
}
