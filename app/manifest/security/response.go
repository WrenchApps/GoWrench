package security

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Projection needs a single unambiguous allow-list for every JSON container.
func (s *Schema) CheckProjection() error {
	seen := map[*jsonschema.Schema]bool{}
	var check func(*jsonschema.Schema) error
	check = func(node *jsonschema.Schema) error {
		if seen[node] {
			return nil
		}
		seen[node] = true
		if len(node.AnyOf)+len(node.OneOf)+len(node.AllOf) > 0 || node.Not != nil {
			return errors.New("schema alternatives and not cannot be projected")
		}
		if node.Ref != nil {
			if node.Properties != nil || node.Items2020 != nil {
				return errors.New("declare properties and items in the referenced schema")
			}
			return check(node.Ref)
		}
		if node.Types == nil {
			return errors.New("projection requires explicit types or schemaId")
		}
		types := node.Types.ToStrings()
		if slices.Contains(types, "object") && node.Properties == nil {
			return errors.New("object projection requires properties")
		}
		if slices.Contains(types, "array") && node.Items2020 == nil {
			return errors.New("array projection requires items")
		}
		for name, child := range node.Properties {
			if err := check(child); err != nil {
				return fmt.Errorf("property %s: %w", name, err)
			}
		}
		if node.Items2020 != nil {
			return check(node.Items2020)
		}
		return nil
	}
	return check(s.compiled)
}

func projectValue(schema *jsonschema.Schema, value any) {
	for schema.Ref != nil {
		schema = schema.Ref
	}
	switch v := value.(type) {
	case map[string]any:
		for name, item := range v {
			child, ok := schema.Properties[name]
			if !ok {
				delete(v, name)
				continue
			}
			projectValue(child, item)
		}
	case []any:
		if schema.Items2020 != nil {
			for _, item := range v {
				projectValue(schema.Items2020, item)
			}
		}
	}
}

// Response validates what the caller will receive. Validation-only mode keeps
// the original bytes. Never forward upstream data or diagnostic text on failure.
func (s *Schema) Response(data []byte, project bool) ([]byte, error) {
	value, err := decodeSchemaJSON(data)
	if err != nil {
		return nil, err
	}
	if project {
		projectValue(s.compiled, value)
	}
	if s.compiled.Validate(value) != nil {
		return nil, errors.New("response does not match schema")
	}
	if project {
		return json.Marshal(value)
	}
	return data, nil
}
