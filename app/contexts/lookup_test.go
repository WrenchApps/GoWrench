package contexts_test

import (
	"testing"
	"wrench/app/contexts"
)

func TestBodyLookupIsolation(t *testing.T) {
	var b contexts.BodyContext
	lookup := func(path string) any { return contexts.GetValueBodyContext("bodyContext."+path, &b) }
	data := []byte(`{"items":[{"id":1}]}`)
	b.SetBody(data)
	items := lookup("items").([]any)
	items[0].(map[string]any)["id"] = 9
	if lookup("items[0].id") != float64(1) {
		t.Fatal("shared nested fields")
	}
	data[len(data)-4] = '2'
	if lookup("items[0].id") != float64(2) {
		t.Fatal("stale lookup after edit")
	}
	b.SetBodyPreserved("saved", data)
	b.SetMapObject(map[string]any{"id": 3})
	if lookup("id") != float64(3) || lookup("actions.saved.items[0].id") != float64(2) {
		t.Fatal("current and preserved mixed")
	}
	b.SetBodyPreserved("saved", []byte(`{"id":false}`))
	if lookup("actions.saved.id") != false {
		t.Fatal("stale preserved value")
	}
	b.SetBody([]byte("invalid"))
	if lookup("id") != nil || lookup("currentBody") != "invalid" {
		t.Fatal("invalid JSON fallback")
	}
}
