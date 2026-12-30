package security

import (
	"strings"
	"testing"
)

func TestResponseSchemaProjection(t *testing.T) {
	schemas, err := CompileSchemas(schemaFixture(t, `
- id: customer
  type: object
  required: [id]
  properties:
    id: {type: integer}
- id: orders
  type: object
  required: [customers]
  properties:
    customers:
      type: array
      items: {schemaId: customer}
`))
	if err != nil {
		t.Fatal(err)
	}
	s := schemas["orders"]
	if err := s.CheckProjection(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ input, expected string }{
		{`{"extra":1,"customers":[{"id":9007199254740993,"private":1}]}`, `{"customers":[{"id":9007199254740993}]}`},
		{`{"customers":[]}`, `{"customers":[]}`},
	} {
		out, err := s.Response([]byte(tc.input), true)
		if err != nil || string(out) != tc.expected {
			t.Fatalf("%s %v", out, err)
		}
		raw, err := s.Response([]byte(tc.input), false)
		if err != nil || string(raw) != tc.input {
			t.Fatalf("lost original bytes: %s", raw)
		}
	}
	for _, input := range []string{`{"customers":[{}]}`, `{"customers":[{"id":"secret"}]}`, `{"customers":[],"customers":[]}`, `{}{}`, `null`, `{"customers":false}`} {
		out, err := s.Response([]byte(input), true)
		if err == nil || out != nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("unsafe response %q %v", out, err)
		}
	}
}

func TestResponseSchemaAmbiguous(t *testing.T) {
	for _, fields := range []string{"type: object", "type: array", "oneOf: [{type: integer}, {type: string}]", "type: object, properties: {key: {}}"} {
		schemas, err := CompileSchemas(schemaFixture(t, "- {id: demo, "+fields+"}"))
		if err != nil {
			t.Fatal(err)
		}
		if schemas["demo"].CheckProjection() == nil {
			t.Errorf("projection accepted %s", fields)
		}
	}
}
