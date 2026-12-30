package api_settings

import (
	"fmt"
	"strings"
	"wrench/app/manifest/expressions"

	"gopkg.in/yaml.v3"
	"wrench/app/manifest/validation"
)

// FlowStep either invokes one action or chooses one ordered list of action IDs.
type FlowStep struct {
	Parallel []string            `yaml:"parallel"`
	ActionID string              `yaml:"actionId"`
	If       string              `yaml:"if"`
	Equals   *string             `yaml:"equals"`
	Then     []string            `yaml:"then"`
	Else     []string            `yaml:"else"`
	Switch   string              `yaml:"switch"`
	Cases    map[string][]string `yaml:"cases"`
	Default  []string            `yaml:"default"`
}

func (s *FlowStep) UnmarshalYAML(n *yaml.Node) error {
	type plain FlowStep
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("api.endpoints.flow expects a step object")
	}
	for i := 0; i < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		switch k {
		case "if", "switch", "actionId":
			if strings.TrimSpace(v.Value) == "" {
				return fmt.Errorf("api.endpoints.flow.%s cannot be empty", k)
			}
		case "parallel", "equals", "then", "else", "cases", "default":
		default:
			return fmt.Errorf("unknown api.endpoints.flow field %q", k)
		}
		if v.Tag == "!!null" {
			return fmt.Errorf("api.endpoints.flow.%s cannot be null", k)
		}
	}
	return n.Decode((*plain)(s))
}

// Conditions read one request or body value. Function calls require an action context.
func validSelector(expr string) bool {
	if strings.Contains(expr, "|") {
		source, _, err := expressions.Parse(expr)
		if err != nil {
			return false
		}
		expr = source
	}
	path, ok := strings.CutPrefix(expr, "{{")
	if !ok {
		return false
	}
	path, ok = strings.CutSuffix(path, "}}")
	if !ok || path == "" || strings.HasPrefix(path, ".") || strings.ContainsAny(path, "{}? \t\r\n") || strings.HasSuffix(path, ".") || strings.Contains(path, "..") {
		return false
	}
	if strings.HasPrefix(path, "wrenchContext.") {
		return strings.HasPrefix(path, "wrenchContext.request.headers.") || strings.HasPrefix(path, "wrenchContext.request.uri.params.") || path == "wrenchContext.request.uri" || path == "wrenchContext.response.httpStatusCode"
	}
	return !strings.HasPrefix(path, "func.") && !strings.HasPrefix(path, "time") && path != "uuid"
}

func (ep EndpointSettings) ValidateFlow() validation.ValidateResult {
	var result validation.ValidateResult
	if ep.Flow == nil {
		return result
	}
	prefix := fmt.Sprintf("api.endpoints[%s].flow", ep.Route)
	if len(ep.Flow) == 0 || ep.ActionID != "" || ep.FlowActionID != nil || ep.IsProxy || ep.StreamResponse {
		result.AddError(prefix + " must be non-empty and cannot be used with actionId, flowActionId, isProxy or streamResponse")
	}
	for i, s := range ep.Flow {
		field := fmt.Sprintf("%s[%d]", prefix, i)
		hasIf := s.If != "" || s.Then != nil || s.Else != nil || s.Equals != nil
		hasSwitch := s.Switch != "" || s.Cases != nil || s.Default != nil
		switch {
		case s.Parallel != nil:
			if s.ActionID != "" || hasIf || hasSwitch || len(s.Parallel) < 2 || len(s.Parallel) > 8 {
				result.AddError(field + ".parallel must be a standalone list of 2 to 8 distinct action IDs")
			}
			seen := map[string]bool{}
			for _, id := range s.Parallel {
				if id == "" || seen[id] {
					result.AddError(field + ".parallel requires distinct non-empty action IDs")
					break
				}
				seen[id] = true
			}
		case s.ActionID != "" && !hasIf && !hasSwitch:
		case s.ActionID == "" && hasIf && !hasSwitch:
			if !validSelector(s.If) || len(s.Then) == 0 || s.Else != nil && len(s.Else) == 0 {
				result.AddError(field + " requires an if expression, then IDs and optional non-empty else IDs")
			}
		case s.ActionID == "" && !hasIf && hasSwitch:
			if !validSelector(s.Switch) || len(s.Cases) == 0 || s.Default != nil && len(s.Default) == 0 {
				result.AddError(field + " requires a switch expression, cases and optional non-empty default IDs")
			}
			for _, ids := range s.Cases {
				if len(ids) == 0 {
					result.AddError(field + ".cases requires non-empty action lists")
					break
				}
			}
		default:
			result.AddError(field + " requires exactly one of actionId, parallel, if or switch")
		}
	}
	return result
}
