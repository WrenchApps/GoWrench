package security

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"unicode/utf8"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

type Schema struct {
	compiled *jsonschema.Schema
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// CompileSchemas resolves references against the merged manifest. Generated
// resource names never contain user input and the loader cannot read files.
func CompileSchemas(definitions []map[string]any) (map[string]*Schema, error) {
	if len(definitions) == 0 {
		return nil, nil
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.AssertFormat()
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	byID := make(map[string]map[string]any)
	urls := make(map[string]string)
	for i, def := range definitions {
		id, _ := def["id"].(string)
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("schemas[%d].id is required", i)
		}
		if _, found := byID[id]; found {
			return nil, fmt.Errorf("duplicate schema id %q", id)
		}
		// YAML permits non-finite numeric bounds. A JSON Schema compiler
		// cannot represent them and may otherwise drop the constraint.
		if _, err := json.Marshal(def); err != nil {
			return nil, fmt.Errorf("schema %q: %w", id, err)
		}
		byID[id] = maps.Clone(def)
		delete(byID[id], "id")
		urls[id] = fmt.Sprintf("https://schemas.invalid/%d", i)
	}
	// A resource under construction has an empty URL in registered.
	registered := make(map[string]string)
	var register func(string) (string, error)
	register = func(id string) (string, error) {
		if url, seen := registered[id]; seen {
			if url == "" {
				return "", fmt.Errorf("circular schemaId %q", id)
			}
			return url, nil
		}
		if _, ok := byID[id]; !ok {
			return "", fmt.Errorf("unknown schemaId %q", id)
		}
		registered[id] = ""
		doc, err := schemaDocument(byID[id], register)
		if err != nil {
			return "", fmt.Errorf("schema %q: %w", id, err)
		}
		if err := compiler.AddResource(urls[id], doc); err != nil {
			return "", fmt.Errorf("schema %q: %w", id, err)
		}
		registered[id] = urls[id]
		return urls[id], nil
	}
	return compileRegisteredSchemas(definitions, compiler, register)
}

// Walk only schema positions. Property names and literal enum values can
// themselves contain "schemaId" and must remain unchanged.
func schemaDocument(value any, resolve func(string) (string, error)) (any, error) {
	if b, ok := value.(bool); ok {
		return b, nil
	}
	obj, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("expected a schema object")
	}
	doc := make(map[string]any, len(obj))
	for k, v := range obj {
		if err := translateKeyword(doc, k, v, resolve); err != nil {
			return nil, err
		}
	}
	return doc, nil
}

func decodeSchemaJSON(body []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	value, err := schemaValue(decoder, 0)
	if _, end := decoder.Token(); err != nil || end != io.EOF || !utf8.Valid(body) {
		return nil, errors.New("invalid JSON body")
	}
	return value, nil
}

func (s *Schema) Validate(body []byte) []FieldError {
	value, err := decodeSchemaJSON(body)
	if err != nil {
		return []FieldError{{Message: "Invalid JSON body"}}
	}
	if err := s.compiled.Validate(value); err != nil {
		var validation *jsonschema.ValidationError
		if errors.As(err, &validation) {
			return schemaErrors(nil, validation)
		}
		return []FieldError{{Message: "Invalid request body"}}
	}
	return nil
}

// Reject duplicate names rather than validate a different value from the
// one that an upstream parser might see. Bound nesting and numeric work.
func schemaValue(dec *json.Decoder, depth int) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := token.(type) {
	case json.Delim:
		if depth >= 128 {
			return nil, errors.New("excessive nesting")
		}
		if t == '{' {
			return schemaObject(dec, depth)
		}
		array := []any{}
		for dec.More() {
			child, err := schemaValue(dec, depth+1)
			if err != nil {
				return nil, err
			}
			array = append(array, child)
		}
		_, err = dec.Token()
		return array, err
	case json.Number:
		if len(t) > 1024 {
			return nil, errors.New("number too long")
		}
		if i := strings.IndexAny(string(t), "eE"); i >= 0 {
			exp, err := json.Number(t[i+1:]).Int64()
			if err != nil || exp > 1024 || exp < -1024 {
				return nil, errors.New("exponent out of range")
			}
		}
	}
	return token, nil
}

var schemaEscape = strings.NewReplacer("~", "~0", "/", "~1")

// The library's error strings may include submitted values. Return only
// pointers and keyword names, bounded even for very large invalid arrays.
func schemaErrors(out []FieldError, e *jsonschema.ValidationError) []FieldError {
	const limit = 32
	if len(e.Causes) > 0 {
		for _, cause := range e.Causes {
			if len(out) >= limit {
				break
			}
			out = schemaErrors(out, cause)
		}
		return out
	}
	var field strings.Builder
	for _, part := range e.InstanceLocation {
		field.WriteByte('/')
		field.WriteString(schemaEscape.Replace(part))
	}
	if required, ok := e.ErrorKind.(*kind.Required); ok {
		for _, name := range required.Missing {
			if len(out) >= limit {
				break
			}
			out = append(out, FieldError{field.String() + "/" + schemaEscape.Replace(name), "Required field is missing"})
		}
		return out
	}
	message := "Invalid value"
	if keyword := e.ErrorKind.KeywordPath(); len(keyword) > 0 {
		message = "Failed " + keyword[0] + " validation"
	}
	return append(out, FieldError{field.String(), message})
}

func schemaObject(dec *json.Decoder, depth int) (any, error) {
	obj := make(map[string]any)
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name, ok := key.(string)
		if _, seen := obj[name]; !ok || seen {
			return nil, errors.New("invalid object key")
		}
		obj[name], err = schemaValue(dec, depth+1)
		if err != nil {
			return nil, err
		}
	}
	_, err := dec.Token()
	return obj, err
}

func schemaProperties(v any, resolve func(string) (string, error)) (any, error) {
	props, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("properties must be an object")
	}
	translated := make(map[string]any, len(props))
	for name, child := range props {
		sub, err := schemaDocument(child, resolve)
		if err != nil {
			return nil, fmt.Errorf("properties.%s: %w", name, err)
		}
		translated[name] = sub
	}
	return translated, nil
}

func schemaAlternatives(k string, v any, resolve func(string) (string, error)) (any, error) {
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an array", k)
	}
	translated := make([]any, len(list))
	for i, child := range list {
		sub, err := schemaDocument(child, resolve)
		if err != nil {
			return nil, fmt.Errorf("%s[%d]: %w", k, i, err)
		}
		translated[i] = sub
	}
	return translated, nil
}

func compileRegisteredSchemas(definitions []map[string]any, compiler *jsonschema.Compiler, register func(string) (string, error)) (map[string]*Schema, error) {
	compiled := make(map[string]*Schema)
	for _, def := range definitions {
		id := def["id"].(string)
		url, err := register(id)
		if err != nil {
			return nil, err
		}
		schema, err := compiler.Compile(url)
		if err != nil {
			return nil, fmt.Errorf("schema %q: %w", id, err)
		}
		compiled[id] = &Schema{compiled: schema}
	}
	return compiled, nil
}

func translateKeyword(doc map[string]any, k string, v any, resolve func(string) (string, error)) error {
	switch k {
	case "schemaId":
		id, ok := v.(string)
		if !ok || strings.TrimSpace(id) == "" {
			return errors.New("schemaId must be a nonempty string")
		}
		ref, err := resolve(id)
		if err != nil {
			return err
		}
		doc["$ref"] = ref
	case "properties":
		translated, err := schemaProperties(v, resolve)
		if err != nil {
			return err
		}
		doc[k] = translated
	case "items", "additionalProperties", "not":
		sub, err := schemaDocument(v, resolve)
		if err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
		doc[k] = sub
	case "anyOf", "allOf", "oneOf":
		translated, err := schemaAlternatives(k, v, resolve)
		if err != nil {
			return err
		}
		doc[k] = translated
	case "format":
		switch v {
		case "uuid", "email", "date", "date-time", "time", "ipv4", "ipv6", "uri", "hostname":
			doc[k] = v
		default:
			return errors.New("unsupported format")
		}
	case "type", "title", "description", "enum", "const", "required", "maxProperties", "minProperties",
		"minLength", "maxLength", "pattern", "minimum", "maximum", "multipleOf", "exclusiveMinimum", "exclusiveMaximum",
		"minItems", "maxItems", "uniqueItems":
		doc[k] = v
	default:
		return fmt.Errorf("unsupported schema keyword %q", k)
	}
	return nil
}
