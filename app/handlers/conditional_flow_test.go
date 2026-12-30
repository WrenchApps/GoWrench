package handlers

import (
	"context"
	"testing"
	"wrench/app/contexts"
	"wrench/app/manifest/api_settings"
)

type flowProbe struct{ calls int }

func (*flowProbe) SetNext(Handler)                                                      {}
func (p *flowProbe) Do(context.Context, *contexts.WrenchContext, *contexts.BodyContext) { p.calls++ }

func TestConditionalGuards(t *testing.T) {
	for _, w := range []*contexts.WrenchContext{{HasError: true}, {HasCache: true}, {Unauthorized: true}} {
		selected, fallback, after := new(flowProbe), new(flowProbe), new(flowProbe)
		d := decisionHandler{step: api_settings.FlowStep{If: "{{enabled}}"}, routes: map[string]Handler{"true": selected}, fallback: fallback, join: &flowJunction{next: after}}
		d.Do(context.Background(), w, &contexts.BodyContext{CurrentBodyByteArray: []byte(`{"enabled":true}`)})
		if selected.calls != 0 || fallback.calls != 0 || after.calls != 1 {
			t.Fatal("guard must bypass both branches and continue exactly once")
		}
	}
}

func TestConditionalPreservedAndStatus(t *testing.T) {
	b := &contexts.BodyContext{HttpStatusCode: 201}
	b.SetBody([]byte(`{"enabled":false}`))
	b.SetBodyPreserved("lookup", []byte(`{"enabled":true}`))
	for expr, want := range map[string]string{"{{bodyContext.actions.lookup.enabled}}": "true", "{{enabled}}": "false", "{{wrenchContext.response.httpStatusCode}}": "201"} {
		p := new(flowProbe)
		d := decisionHandler{step: api_settings.FlowStep{Switch: expr}, routes: map[string]Handler{want: p}, fallback: new(flowProbe)}
		d.Do(context.Background(), &contexts.WrenchContext{}, b)
		if p.calls != 1 {
			t.Errorf("wrong branch for %s", expr)
		}
	}
}
