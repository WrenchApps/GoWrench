package security

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func schemaFixture(t *testing.T, data string) []map[string]any {
	t.Helper()
	var defs []map[string]any
	if err := yaml.Unmarshal([]byte(data), &defs); err != nil {
		t.Fatal(err)
	}
	return defs
}

func TestSchemaCompilation(t *testing.T) {
	if empty, err := CompileSchemas(nil); err != nil || len(empty) != 0 {
		t.Fatalf("empty manifest: %v %v", empty, err)
	}
	for _, input := range []string{
		"[{}]", "[{id: x}, {id: x}]", "[{id: x, schemaId: unknown}]",
		"[{id: x, schemaId: y}, {id: y, items: {schemaId: x}}]",
		"[{id: x, type: bogus}]", "[{id: x, maxLenght: 3}]", "[{id: x, format: typo}]",
		"[{id: x, $ref: 'file:///never'}]", "[{id: x, properties: {x: {schemaId: ''}}}]",
		"[{id: x, multipleOf: 0}]", "[{id: x, pattern: '['}]",
		"[{id: x, minimum: .nan}]", "[{id: x, maximum: .inf}]",
	} {
		if _, err := CompileSchemas(schemaFixture(t, input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}

func TestSchemaReferences(t *testing.T) {
	input := `
- id: batch
  type: object
  required: [contacts]
  additionalProperties: false
  properties:
    contacts:
      type: array
      minItems: 1
      uniqueItems: true
      items: {schemaId: contact}
    schemaId:
      anyOf: [{type: "null"}, {type: integer, minimum: 1}]
- id: contact
  type: object
  required: [email]
  properties:
    email: {type: string, format: email}
`
	defs := schemaFixture(t, input)
	schemas, err := CompileSchemas(defs)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(defs, schemaFixture(t, input)) {
		t.Fatal("mutated manifest")
	}
	schema := schemas["batch"]
	for _, tc := range []struct{ body, field string }{
		{`{"contacts":[{"email":"user@example.org"}],"schemaId":null}`, "valid"},
		{`{"contacts":[{"email":"private"}]}`, "/contacts/0/email"},
		{`{"contacts":[{}]}`, "/contacts/0/email"},
		{`{"contacts":[]}`, "/contacts"},
		{`{"contacts":[{"email":"user@example.org"},{"email":"user@example.org"}]}`, "/contacts"},
		{`{"contacts":[{"email":"user@example.org"}],"schemaId":0}`, "/schemaId"},
		{`{"contacts":[{"email":"user@example.org"}],"other":"private"}`, ""},
		{`{"contacts":[], "contacts":[{"email":"user@example.org"}]}`, ""},
		{`{"contacts":[{"email":"user@example.org"}]}{}`, ""},
		{`{"contacts":[{"email":"user@example.org"}],"schemaId":1e9999999}`, ""},
		{`{`, ""}, {"", ""},
	} {
		failure := schema.Validate([]byte(tc.body))
		if tc.field == "valid" {
			if failure != nil {
				t.Errorf("rejected valid request: %v", failure)
			}
			continue
		}
		raw, _ := json.Marshal(failure)
		if len(failure) == 0 || failure[0].Field != tc.field || strings.Contains(string(raw), "private") {
			t.Errorf("body %s: expected error for %q, got %s", tc.body, tc.field, raw)
		}
	}
}

func TestSchemaErrorBounds(t *testing.T) {
	schemas, err := CompileSchemas(schemaFixture(t, "[{id: x, type: array, items: {required: ['a/b~c']}}]"))
	if err != nil {
		t.Fatal(err)
	}
	failures := schemas["x"].Validate([]byte("[" + strings.Repeat("{},", 50) + "{}]"))
	if len(failures) != 32 || failures[0].Field != "/0/a~1b~0c" {
		t.Fatalf("unexpected errors: %v", failures)
	}
}
