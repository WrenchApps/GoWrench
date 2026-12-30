package handlers

import (
	"context"
	"maps"
	"net/http"
	"sync"

	"wrench/app/contexts"
	"wrench/app/manifest/application_settings"
)

type parallelBranch struct {
	id   string
	head Handler
}

type parallelGroup struct {
	branches []parallelBranch
	next     Handler
}

func newParallelGroup(ids []string, cfg *application_settings.ApplicationSettings, breakers map[string]*circuitBreaker) *parallelGroup {
	group := new(parallelGroup)
	for _, id := range ids {
		action, err := cfg.GetActionById(id)
		if err != nil {
			panic(err)
		} // All IDs are checked by ValidateFlows at startup.
		// The group preserves the final output, including the branch's after map.
		local := *action
		if local.Body != nil {
			body := *local.Body
			body.PreserveCurrentBody = false
			local.Body = &body
		}
		start := new(flowJunction)
		buildChainToAction(start, cfg, &local, breakers)
		group.branches = append(group.branches, parallelBranch{id, start.next})
	}
	return group
}

func (g *parallelGroup) SetNext(next Handler) { g.next = next }

type branchResult struct {
	body            []byte
	failed, unknown bool
}

func (p parallelBranch) execute(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) (result branchResult) {
	local := *w
	// A panic in a worker is outside net/http's recovery boundary.
	defer func() {
		if recover() != nil {
			result.failed = true
			result.unknown = true
		}
		result.unknown = result.unknown || local.HTTPResultUnknown
	}()
	local.ResponseWriter = nil
	if w.Request != nil {
		local.Request = w.Request.Clone(w.Request.Context())
	}
	local.SecurityHeaders = maps.Clone(w.SecurityHeaders)
	local.HTTPResultUnknown = false
	// Body bytes and previous results are immutable. Actions replace, never edit, them.
	body := &contexts.BodyContext{
		CurrentBodyByteArray: b.GetCurrentBody(),
		BodyPreserved:        maps.Clone(b.BodyPreserved),
		Headers:              maps.Clone(b.Headers),
		ContentType:          b.ContentType,
		HttpStatusCode:       b.HttpStatusCode,
	}
	p.head.Do(ctx, &local, body)
	result.failed = local.HasError || local.Unauthorized || body.HttpStatusCode >= 400
	result.body = body.GetCurrentBody()
	return result
}

func (g *parallelGroup) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	if !w.HasCache && !w.Unauthorized && !w.HasError {
		groupCtx, span := w.GetSpan2(ctx, "flow.parallel")
		results := make([]branchResult, len(g.branches))
		var workers sync.WaitGroup
		for i, branch := range g.branches {
			workers.Go(func() { results[i] = branch.execute(groupCtx, w, b) })
		}
		workers.Wait()
		failed := false
		for _, r := range results {
			w.HTTPResultUnknown = w.HTTPResultUnknown || r.unknown
			failed = failed || r.failed
		}
		if failed {
			b.Headers = nil
			b.ContentType = "text/plain"
			w.SetHasError3(span, "Parallel action failed.", nil, http.StatusBadGateway, b)
		} else {
			for i, r := range results {
				b.SetBodyPreserved(g.branches[i].id, r.body)
			}
		}
		span.End()
	}
	g.next.Do(ctx, w, b)
}
