package integration_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestOrderJourney(t *testing.T) {
	steps := []string{"quote", "stock", "reserve", "pay", "issue", "confirm"}
	for _, tc := range []struct {
		name, fail     string
		code, executed int
		want           string
	}{
		{"confirmed", "", 201, 6, `{"receipt":"A1"}`},
		{"out of stock", "stock", 409, 2, `{"error":"stock"}`},
		{"payment declined", "pay", 402, 4, `{"error":"pay"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var seen []string
			inputs := []string{"A1", "A1", "stock", "reserve", "pay", "issue"}
			dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				i := len(seen)
				step, quote, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
				seen = append(seen, step)
				var body struct{ ID string }
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || i >= len(inputs) || body.ID != inputs[i] || r.Method != "POST" {
					t.Errorf("step %s input %v err %v", step, body, err)
					w.WriteHeader(400)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				if step == tc.fail {
					w.WriteHeader(tc.code)
					fmt.Fprintf(w, `{"error":"%s"}`, step)
					return
				}
				if step == "confirm" {
					if quote != "quote" {
						t.Error("lost quote from first step")
					}
					w.WriteHeader(201)
					fmt.Fprint(w, `{"id":"A1","internal":true}`)
					return
				}
				fmt.Fprintf(w, `{"id":"%s"}`, step)
			}))
			defer dest.Close()
			var manifest strings.Builder
			manifest.WriteString(`service: {name: checkout, version: "1"}
api:
  endpoints: [{route: /orders, method: post, flowActionId: [quote,stock,reserve,pay,issue,confirm]}]
contract:
  maps:
    - {id: public, rename: ["id:receipt"], remove: [internal]}
actions:
`)
			for _, step := range steps {
				fmt.Fprintf(&manifest, "  - id: %s\n    type: httpRequest\n", step)
				path := step
				switch step {
				case "quote":
					manifest.WriteString("    body: {preserveCurrentBody: true}\n")
				case "confirm":
					path += "/{{bodyContext.actions.quote.id}}"
					manifest.WriteString("    trigger: {after: {contractMapId: public}}\n")
				}
				fmt.Fprintf(&manifest, "    http: {request: {method: post, url: %q}}\n", dest.URL+"/"+path)
			}
			h := router(t, install(t, parse(t, manifest.String())))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/orders", strings.NewReader(`{"id":"A1"}`)))
			mu.Lock()
			defer mu.Unlock()
			if w.Code != tc.code || w.Body.String() != tc.want || !reflect.DeepEqual(seen, steps[:tc.executed]) {
				t.Fatalf("status=%d body=%s effects=%v", w.Code, w.Body, seen)
			}
		})
	}
}
