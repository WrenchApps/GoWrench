package maps

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// Operation is one ordered transformation. Each selects an array of objects.
type Operation struct {
	Op         string   `yaml:"op"`
	Field      string   `yaml:"field"`
	To         string   `yaml:"to"`
	Value      *string  `yaml:"value"`
	Find       string   `yaml:"find"`
	Fields     []string `yaml:"fields"`
	Key        string   `yaml:"key"`
	Each       string   `yaml:"each"`
	WhenStatus *int     `yaml:"whenStatus"`
}

// Reject typos such as an ignored condition before serving requests.
func (o *Operation) UnmarshalYAML(n *yaml.Node) error {
	type plain Operation
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("contract.maps.operations requires an object")
	}
	for i := 0; i < len(n.Content); i += 2 {
		switch n.Content[i].Value {
		case "op", "field", "to", "value", "find", "fields", "key", "each", "whenStatus":
		default:
			return fmt.Errorf("unknown contract.maps.operations field %q", n.Content[i].Value)
		}
		if n.Content[i+1].Tag == "!!null" {
			return fmt.Errorf("contract.maps.operations does not accept null options")
		}
	}
	return n.Decode((*plain)(o))
}

func validPath(p string) bool {
	return p != "" && !strings.ContainsAny(p, " \t\r\n:[]") && !strings.Contains(p, "..") && !strings.HasPrefix(p, ".") && !strings.HasSuffix(p, ".")
}

func (o Operation) validate() error {
	if o.WhenStatus != nil && (*o.WhenStatus < 100 || *o.WhenStatus > 599) {
		return fmt.Errorf("whenStatus must be between 100 and 599")
	}
	if o.Key != "" && ((o.Op != "sum" && o.Op != "avg") || !validPath(o.Key)) {
		return fmt.Errorf("key requires sum or avg and a valid path")
	}
	if o.Each != "" && !validPath(o.Each) {
		return fmt.Errorf("invalid each path")
	}
	if o.Op == "select" || o.Op == "remove" {
		if len(o.Fields) == 0 || o.Field != "" || o.Value != nil || o.Find != "" || o.To != "" {
			return fmt.Errorf("%s requires fields only", o.Op)
		}
		for _, p := range o.Fields {
			if !validPath(p) || strings.Contains(p, ".") {
				return fmt.Errorf("fields must be direct property names")
			}
		}
		return nil
	}
	if len(o.Fields) > 0 || !validPath(o.Field) {
		return fmt.Errorf("expected field and no fields list")
	}
	var needTo, needValue bool
	switch o.Op {
	case "rename", "duplicate", "count", "sum", "avg":
		needTo = true
	case "new", "concatenate", "replace", "math", "format", "convert":
		needValue = true
	case "trim", "uppercase", "lowercase":
	default:
		return fmt.Errorf("unknown op %q", o.Op)
	}
	if needTo != (o.To != "") || (needTo && !validPath(o.To)) {
		return fmt.Errorf("invalid or missing to for %s", o.Op)
	}
	if needValue != (o.Value != nil) {
		return fmt.Errorf("invalid or missing value for %s", o.Op)
	}
	if (o.Op == "replace") != (o.Find != "") {
		return fmt.Errorf("find is required only for replace")
	}
	switch o.Op {
	case "convert":
		switch *o.Value {
		case "string", "integer", "decimal", "boolean":
		default:
			return fmt.Errorf("invalid conversion type")
		}
	case "math":
		expr := o.Field + *o.Value
		if strings.IndexAny(expr, "+-*/") != len(o.Field) || !mathExprRe.MatchString(expr) {
			return fmt.Errorf("invalid math operator or factor")
		}
	case "format":
		if *o.Value == "" {
			return fmt.Errorf("format requires a date layout")
		}
	}
	return nil
}
