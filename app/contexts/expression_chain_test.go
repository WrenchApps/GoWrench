package contexts

import (
	"encoding/json"
	"testing"
)

func TestExpressionChain(t *testing.T) {
	b := new(BodyContext)
	b.SetBody([]byte(`{"text":" Café ","zero":0,"flag":false,"n":"1.250","list":[3,2],"empty":"  "}`))
	for expr, want := range map[string]any{
		"{{text | trim | uppercase}}": "CAFÉ", "{{text|trim|lowercase|length}}": 4,
		"{{list | length}}": 2, "{{zero | string | integer}}??x": int64(0), "{{flag|string|boolean}}???other": false,
		"{{n|decimal}}": json.Number("1.25"), "{{text|integer}}??missing": "missing", "{{empty|trim}}???guest": "guest",
		"{{text|trim|base64}}": "Q2Fmw6k=", "{{text|trim|base64url}}": "Q2Fmw6k", "{{text|trim|urlquery}}": "Caf%C3%A9",
		"{{missing|trim}}??{{text|trim}}": "Café", "{{text}}": " Café ",
	} {
		if got := GetCalculatedValue(expr, new(WrenchContext), b, nil); got != want {
			t.Errorf("%s got %#v want %#v", expr, got, want)
		}
	}
}
