package integration_test

import (
	"net/http/httptest"
	"os"
	"testing"
)

func TestLegacy(t *testing.T) {
	data, err := os.ReadFile("testdata/legacy-flow.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, first, last string
		want              int
	}{
		{"original", "", "", 200}, {"inherit", "201", "", 201}, {"explicit", "201", "202", 202}, {"expression", "201", "{{wrenchContext.response.httpStatusCode}}", 201}, {"invalid", "201", "{{wrenchContext.request.header.missing}}", 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := install(t, parse(t, string(data)))
			if tc.first != "" {
				cfg.Actions[0].Http.Mock.StatusCode = tc.first
			}
			cfg.Actions[1].Http.Mock.StatusCode = tc.last
			w := httptest.NewRecorder()
			router(t, cfg).ServeHTTP(w, httptest.NewRequest("GET", "/hello", nil))
			if w.Code != tc.want || (tc.want != 500 && (w.Header().Get("X-Flow") != "complete" || w.Body.String() != `{"message":"Hello, GoWrench!"}`)) {
				t.Errorf("got %d %s %v", w.Code, w.Body, w.Header())
			}
		})
	}
	cfg := install(t, parse(t, string(data)))
	cfg.Actions[1].Http.Mock.MirrorBody = false
	if !cfg.Actions[1].Http.Mock.Valid().HasError() {
		t.Error("missing mock status accepted without mirrorBody")
	}
}
