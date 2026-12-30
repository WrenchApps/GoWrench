package maps

import (
	"fmt"
	"slices"
	"strings"
	"wrench/app/manifest/expressions"
	"wrench/app/manifest/validation"
)

type ContractMapSetting struct {
	Operations  []Operation     `yaml:"operations"`
	Id          string          `yaml:"id"`
	Rename      []string        `yaml:"rename"`
	Remove      []string        `yaml:"remove"`
	Sequence    []string        `yaml:"sequence"`
	New         []string        `yaml:"new"`
	Duplicate   []string        `yaml:"duplicate"`
	Parse       *ParseSettings  `yaml:"parse"`
	Format      *FormatSettings `yaml:"format"`
	Math        *MathSettings   `yaml:"math"`
	Concatenate []string        `yaml:"concatenate"`
}

// Configured lists only enabled legacy steps in their original execution order.
func (m ContractMapSetting) Configured() []string {
	var names []string
	for _, step := range []struct {
		name    string
		enabled bool
	}{
		{"rename", len(m.Rename) > 0}, {"new", len(m.New) > 0}, {"duplicate", len(m.Duplicate) > 0},
		{"remove", len(m.Remove) > 0}, {"parse", m.Parse != nil}, {"format", m.Format != nil},
		{"math", m.Math != nil}, {"concatenate", len(m.Concatenate) > 0},
	} {
		if step.enabled {
			names = append(names, step.name)
		}
	}
	return names
}

func (m ContractMapSetting) Valid() validation.ValidateResult {
	var result validation.ValidateResult
	if m.Id == "" {
		result.AddError("contract.maps.id is required")
	}
	fail := func(msg string) { result.AddError(fmt.Sprintf("contract.maps[%s].%s", m.Id, msg)) }
	if m.Operations != nil {
		if len(m.Operations) == 0 || m.Sequence != nil || m.Rename != nil || m.New != nil || m.Duplicate != nil || m.Remove != nil || m.Parse != nil || m.Format != nil || m.Math != nil || m.Concatenate != nil {
			fail("operations must be non-empty and cannot be combined with legacy steps or sequence")
		}
		for i, op := range m.Operations {
			if op.Value != nil && (op.Op == "new" || op.Op == "concatenate") {
				if err := expressions.Validate(*op.Value); err != nil {
					fail(fmt.Sprintf("operations[%d].value: %v", i, err))
				}
			}
			if err := op.validate(); err != nil {
				fail(fmt.Sprintf("operations[%d]: %v", i, err))
			}
		}
		return result
	}
	for _, fields := range [][]string{m.New, m.Concatenate} {
		for _, entry := range fields {
			_, value, _ := strings.Cut(entry, ":")
			if err := expressions.Validate(value); err != nil {
				fail(err.Error())
			}
		}
	}
	for _, group := range []struct {
		name   string
		fields []string
	}{{"rename", m.Rename}, {"duplicate", m.Duplicate}} {
		for _, p := range group.fields {
			src, dst, ok := strings.Cut(p, ":")
			if !ok || src == "" || dst == "" || strings.ContainsAny(p, " \t") || strings.Contains(dst, ":") {
				fail(group.name + " requires source:destination without spaces")
			}
		}
	}
	for _, p := range m.Remove {
		if p == "" || strings.ContainsAny(p, " \t") {
			fail("remove requires a field without spaces")
		}
	}
	if m.Parse != nil {
		result.AppendValidable(m.Parse)
	}
	if m.Format != nil {
		result.AppendValidable(m.Format)
	}
	if m.Math != nil {
		result.AppendValidable(m.Math)
	}
	if m.Sequence != nil {
		configured := m.Configured()
		if len(m.Sequence) == 0 || len(configured) != len(m.Sequence) {
			fail("sequence must include every configured operation once")
		}
		for i, name := range m.Sequence {
			if !slices.Contains(configured, name) || slices.Contains(m.Sequence[:i], name) {
				fail("sequence contains an unconfigured or repeated operation: " + name)
			}
		}
	}
	return result
}
