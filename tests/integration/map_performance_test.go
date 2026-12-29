package integration_test

import (
	"testing"
	"wrench/app/contexts"
	"wrench/app/json_map"
)

func BenchmarkFallback(b *testing.B) {
	var body contexts.BodyContext
	body.SetBody([]byte(`{"empty":"","flag":false}`))
	w := new(contexts.WrenchContext)
	for b.Loop() {
		if contexts.GetCalculatedValue("{{empty}}???{{flag}}???other", w, &body, nil) != false {
			b.Fatal("fallback")
		}
		if contexts.GetCalculatedValue("{{empty}}??other", w, &body, nil) != "" {
			b.Fatal("empty")
		}
	}
}

func BenchmarkMapWrites(b *testing.B) {
	data := map[string]any{"order": map[string]any{}}
	for b.Loop() {
		json_map.SetValue(data, "order.id", 3)
		json_map.CreateProperty(data, "order.amount", 12)
	}
}

func TestMapWritePaths(t *testing.T) {
	child := map[string]any{}
	data := map[string]any{"order": child}
	json_map.SetValue(data, "order.id", 3)
	json_map.SetValue(data, "missing.name", "legacy")
	json_map.SetValue(data, "order", false)
	json_map.CreateProperty(data, "nested..flag", false)
	json_map.CreateProperty(data, "order", 12)
	if child["id"] != 3 || child["order"] != 12 || data["name"] != "legacy" || data["nested"].(map[string]any)[""].(map[string]any)["flag"] != false {
		t.Fatal(data)
	}
}
