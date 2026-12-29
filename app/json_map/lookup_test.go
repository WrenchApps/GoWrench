package json_map

import "testing"

func TestLookup(t *testing.T) {
	root := map[string]any{"name": "outer", "order": map[string]any{"id": 1, "items": []any{map[string]any{"name": "inner"}}}}
	for _, tc := range []struct {
		path string
		want any
	}{
		{"name", "outer"}, {"order.id", 1}, {"order.items[0].name", "inner"}, {"order.items[1].name", nil}, {"order.items[999999999999999999999].name", nil}, {"order.missing", nil},
	} {
		if v, _ := GetValue(root, tc.path, false); v != tc.want {
			t.Errorf("%s got %v", tc.path, v)
		}
	}
	v, updated := GetValue(root, "order.id", true)
	if v != 1 || updated["name"] != "outer" || updated["order"].(map[string]any)["id"] != nil {
		t.Error("nested delete changed")
	}
}
