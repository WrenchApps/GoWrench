package contexts_test

import (
	"testing"
	"wrench/app/contexts"
	actions "wrench/app/manifest/action_settings"
)

func TestBodySelection(t *testing.T) {
	var b contexts.BodyContext
	b.SetBody([]byte("original"))
	b.SetBodyAction(&actions.ActionSettings{Id: "first", Body: &actions.BodyActionSettings{PreserveCurrentBody: true}}, []byte("saved"))
	for _, tc := range []struct{ use, want string }{{"", "original"}, {"{{bodyContext.currentBody}}", "original"}, {"{{bodyContext.actions.first}}", "saved"}} {
		got, err := b.GetBody(&actions.ActionSettings{Body: &actions.BodyActionSettings{Use: tc.use}})
		if err != nil || string(got) != tc.want {
			t.Errorf("use %q: got %q, %v; want %q", tc.use, got, err, tc.want)
		}
	}
	if _, err := b.GetBody(&actions.ActionSettings{Body: &actions.BodyActionSettings{Use: "{{bodyContext.actions.missing}}"}}); err == nil {
		t.Error("missing reference accepted")
	}
	b.SetBodyAction(&actions.ActionSettings{}, []byte("replacement"))
	if string(b.GetCurrentBody()) != "replacement" {
		t.Error("current body was not replaced")
	}
}

func TestCalculatedFallback(t *testing.T) {
	var b contexts.BodyContext
	b.SetBody([]byte(`{"empty":"","zero":0,"flag":false,"nothing":null}`))
	for _, tc := range []struct {
		expr string
		want any
	}{
		{"{{empty}}??other", ""},
		{"{{empty}}???other", "other"},
		{"{{missing}}??other", "other"},
		{"{{nothing}}??other", "other"},
		{"{{zero}}???other", float64(0)},
		{"{{flag}}???other", false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			got := contexts.GetCalculatedValue(tc.expr, &contexts.WrenchContext{}, &b, nil)
			if got != tc.want {
				t.Errorf("got %#v (%T), want %#v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}
