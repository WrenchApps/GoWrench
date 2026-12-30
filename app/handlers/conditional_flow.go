package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"wrench/app/contexts"
	"wrench/app/manifest/api_settings"
	"wrench/app/manifest/application_settings"
)

// Each branch ends at the same continuation. Nothing in this graph is mutated during a request.
type flowJunction struct{ next Handler }

func (j *flowJunction) SetNext(next Handler) { j.next = next }
func (j *flowJunction) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	j.next.Do(ctx, w, b)
}

type decisionHandler struct {
	step     api_settings.FlowStep
	routes   map[string]Handler
	fallback Handler
	join     *flowJunction
}

func buildFlow(tail Handler, steps []api_settings.FlowStep, cfg *application_settings.ApplicationSettings, breakers map[string]*circuitBreaker) Handler {
	appendActions := func(last Handler, ids []string) Handler {
		for _, id := range ids {
			action, err := cfg.GetActionById(id)
			if err != nil {
				panic(err)
			} // ValidateFlows runs before the HTTP server starts.
			last = buildChainToAction(last, cfg, action, breakers)
		}
		return last
	}
	for _, step := range steps {
		if step.Parallel != nil {
			group := newParallelGroup(step.Parallel, cfg, breakers)
			tail.SetNext(group)
			tail = group
			continue
		}
		if step.ActionID != "" {
			tail = appendActions(tail, []string{step.ActionID})
			continue
		}
		join := new(flowJunction)
		branch := func(ids []string) Handler {
			head := new(flowJunction)
			appendActions(head, ids).SetNext(join)
			return head.next
		}
		d := &decisionHandler{step: step, join: join, routes: make(map[string]Handler)}
		if step.If != "" {
			key := "true"
			if step.Equals != nil {
				key = *step.Equals
			}
			d.routes[key] = branch(step.Then)
			d.fallback = branch(step.Else)
		} else {
			for value, ids := range step.Cases {
				d.routes[value] = branch(ids)
			}
			d.fallback = branch(step.Default)
		}
		tail.SetNext(d)
		tail = join
	}
	return tail
}

func (d *decisionHandler) SetNext(next Handler) { d.join.SetNext(next) }
func (d *decisionHandler) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	if w.HasCache || w.Unauthorized || w.HasError {
		d.join.Do(ctx, w, b)
		return
	}
	selector := d.step.If
	if selector == "" {
		selector = d.step.Switch
	}
	value := contexts.GetCalculatedValue(selector, w, b, nil)
	next := d.fallback
	switch value.(type) {
	case string, bool, float64, json.Number, int:
		if branch, ok := d.routes[fmt.Sprint(value)]; ok {
			next = branch
		}
	}
	next.Do(ctx, w, b)
}
