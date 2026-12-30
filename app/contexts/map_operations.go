package contexts

import (
	"encoding/json"
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"wrench/app/json_map"
	settings "wrench/app/manifest/action_settings"
	"wrench/app/manifest/contract_settings/maps"
)

type mapScope struct {
	input, current, item map[string]any
}

func lookupPath(obj map[string]any, path string) any {
	var v any = obj
	for _, part := range strings.Split(path, ".") {
		parent, _ := v.(map[string]any)
		v = parent[part]
	}
	return v
}

func (s mapScope) resolve(expr string) (any, bool) {
	name, path, ok := strings.Cut(expr, ".")
	if !ok {
		return nil, false
	}
	var src map[string]any
	switch name {
	case "input":
		src = s.input
	case "current":
		src = s.current
	case "item":
		src = s.item
	default:
		return nil, false
	}
	// Assign independent JSON values, even when writing below the source.
	return cloneJSONValue(lookupPath(src, path)), true
}

// ApplyOperations holds all mutable state within a single root object.
func ApplyOperations(root map[string]any, ops []maps.Operation, w *WrenchContext, b *BodyContext, a *settings.ActionSettings) error {
	scope := mapScope{current: root}
	for _, op := range ops {
		if op.Value != nil && strings.Contains(*op.Value, "{{input.") {
			scope.input = cloneJSONValue(root).(map[string]any)
			break
		}
	}
	for step, op := range ops {
		if op.WhenStatus != nil && b.HttpStatusCode != *op.WhenStatus {
			continue
		}
		run := func(item map[string]any) error {
			scope.item = item
			if item == nil {
				return fmt.Errorf("expected an object")
			}
			return scope.apply(op, w, b, a)
		}
		var err error
		if op.Each == "" {
			err = run(root)
		} else {
			items, ok := lookupPath(root, op.Each).([]any)
			if !ok {
				err = fmt.Errorf("expected array at %s", op.Each)
			}
			for i, v := range items {
				item, _ := v.(map[string]any)
				if e := run(item); e != nil {
					err = fmt.Errorf("%s[%d]: %w", op.Each, i, e)
					break
				}
			}
		}
		if err != nil {
			return fmt.Errorf("operations[%d] %s field %q: %w", step, op.Op, op.Field, err)
		}
	}
	return nil
}

func writePath(obj map[string]any, path string, value any) error {
	for {
		key, rest, more := strings.Cut(path, ".")
		if !more {
			obj[key] = value
			return nil
		}
		if _, ok := obj[key]; !ok {
			obj[key] = map[string]any{}
		}
		child, ok := obj[key].(map[string]any)
		if !ok || child == nil {
			return fmt.Errorf("expected object at %s", key)
		}
		obj, path = child, rest
	}
}

func (s mapScope) apply(op maps.Operation, w *WrenchContext, b *BodyContext, a *settings.ActionSettings) error {
	obj := s.item
	switch op.Op {
	case "remove":
		for _, key := range op.Fields {
			delete(obj, key)
		}
		return nil
	case "select":
		for key := range obj {
			if !slices.Contains(op.Fields, key) {
				delete(obj, key)
			}
		}
		return nil
	case "new":
		return writePath(obj, op.Field, calculatedValue(*op.Value, w, b, a, &s))
	}
	v := lookupPath(obj, op.Field)
	if v == nil {
		return fmt.Errorf("missing or null value")
	}
	switch op.Op {
	case "rename", "duplicate":
		if op.Op == "rename" {
			json_map.RemoveProperty(obj, op.Field)
		}
		return writePath(obj, op.To, cloneJSONValue(v))
	case "count", "sum", "avg":
		items, ok := v.([]any)
		if !ok {
			return fmt.Errorf("expected an array")
		}
		result, err := aggregate(items, op)
		if err != nil {
			return err
		}
		return writePath(obj, op.To, result)
	case "math":
		expr := maps.MathSettings{op.Field + *op.Value}
		_, err := ApplyMathOperations(obj, &expr)
		return err
	case "convert":
		result, err := convertScalar(v, *op.Value)
		if err != nil {
			return err
		}
		return writePath(obj, op.Field, result)
	}
	text, ok := v.(string)
	if !ok {
		return fmt.Errorf("expected a string")
	}
	switch op.Op {
	case "trim":
		text = strings.TrimSpace(text)
	case "uppercase":
		text = strings.ToUpper(text)
	case "lowercase":
		text = strings.ToLower(text)
	case "replace":
		text = strings.ReplaceAll(text, op.Find, *op.Value)
	case "concatenate":
		suffix := calculatedValue(*op.Value, w, b, a, &s)
		if suffix == nil {
			return fmt.Errorf("missing or null suffix")
		}
		text += fmt.Sprint(suffix)
	case "format":
		var err error
		text, err = formatDate(text, *op.Value)
		if err != nil {
			return fmt.Errorf("invalid date")
		}
	default:
		return fmt.Errorf("unsupported operation")
	}
	return writePath(obj, op.Field, text)
}

func convertScalar(v any, target string) (any, error) {
	switch v.(type) {
	case string, bool, json.Number, float64, int, int64:
	default:
		return nil, fmt.Errorf("expected a scalar")
	}
	text := fmt.Sprint(v)
	switch target {
	case "string":
		return text, nil
	case "integer":
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return n, nil
		}
	case "decimal":
		if n, ok := decimalOperand(v); ok {
			return decimalNumber(n), nil
		}
	case "boolean":
		if text == "true" || text == "false" {
			return text == "true", nil
		}
	}
	return nil, fmt.Errorf("cannot convert to %s", target)
}

func aggregate(items []any, op maps.Operation) (any, error) {
	if op.Op == "count" {
		return len(items), nil
	}
	total := new(big.Rat)
	for i, v := range items {
		if op.Key != "" {
			obj, _ := v.(map[string]any)
			v = lookupPath(obj, op.Key)
		}
		n, ok := decimalOperand(v)
		if !ok {
			return nil, fmt.Errorf("invalid number at %s[%d] key %q", op.Field, i, op.Key)
		}
		total.Add(total, n)
	}
	if op.Op == "avg" {
		if len(items) == 0 {
			return nil, nil
		}
		total.Quo(total, big.NewRat(int64(len(items)), 1))
	}
	return decimalNumber(total), nil
}
