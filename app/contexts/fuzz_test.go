package contexts_test

import (
	"bytes"
	"strconv"
	"testing"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
	"wrench/app/contexts"
	settings "wrench/app/manifest/action_settings"
)

func FuzzPreservedBody(f *testing.F) {
	f.Add([]byte("original"), []byte(`{"id":42}`))
	f.Add([]byte{}, []byte{0, 255})
	f.Fuzz(func(t *testing.T, current, result []byte) {
		if len(current)+len(result) > 65536 {
			t.Skip()
		}
		var body contexts.BodyContext
		body.SetBody(current)
		body.SetBodyAction(&settings.ActionSettings{Id: "saved", Body: &settings.BodyActionSettings{PreserveCurrentBody: true}}, result)
		got, err := body.GetBody(&settings.ActionSettings{Body: &settings.BodyActionSettings{Use: "{{bodyContext.actions.saved}}"}})
		if err != nil || !bytes.Equal(got, result) || !bytes.Equal(body.GetCurrentBody(), current) {
			t.Fatalf("preserved body mismatch: %v", err)
		}
	})
}

func FuzzActionManifest(f *testing.F) {
	f.Add("200", `{"ok":true}`)
	f.Add("", "")
	f.Add("{{wrenchContext.response.httpStatusCode}}", "line1\nline2")
	f.Fuzz(func(t *testing.T, status, body string) {
		// The manifest accepts text. Arbitrary binary data is covered by FuzzPreservedBody.
		if len(status)+len(body) > 4096 || !utf8.ValidString(status) || !utf8.ValidString(body) {
			t.Skip()
		}
		// Quote both scalars so fuzz data cannot change the surrounding YAML.
		raw := []byte("id: fixture\ntype: httpRequestMock\nhttp:\n  mock:\n    statusCode: " + strconv.QuoteToASCII(status) + "\n    body: " + strconv.QuoteToASCII(body))
		var action settings.ActionSettings
		if err := yaml.Unmarshal(raw, &action); err != nil {
			t.Fatal(err)
		}
		if action.Http == nil || action.Http.Mock == nil || action.Http.Mock.StatusCode != status || action.Http.Mock.Body != body {
			t.Fatal("mock fields changed during YAML round trip")
		}
		if action.Valid().IsSuccess() != (status != "") {
			t.Fatal("status validation changed")
		}
	})
}
