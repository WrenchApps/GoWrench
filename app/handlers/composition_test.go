package handlers

import (
	"context"
	"go.opentelemetry.io/otel/trace/noop"
	"testing"
	"wrench/app/contexts"
	"wrench/app/manifest/security"
)

type branchFunc func(*contexts.WrenchContext, *contexts.BodyContext)

func (f branchFunc) Do(_ context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	f(w, b)
}
func (f branchFunc) SetNext(Handler) {}

func TestParallelIsolation(t *testing.T) {
	for _, fail := range []bool{false, true} {
		parent := &contexts.WrenchContext{Tracer: noop.NewTracerProvider().Tracer("test")}
		body := &contexts.BodyContext{Headers: map[string]string{"key": "initial"}, HttpStatusCode: 200}
		body.SetBodyPreserved("previous", []byte("shared"))
		branch := func(id string) parallelBranch {
			return parallelBranch{id, branchFunc(func(w *contexts.WrenchContext, b *contexts.BodyContext) {
				b.Headers["key"] = id
				b.SetBodyPreserved("previous", []byte(id))
				b.SetBody([]byte(id))
				if fail && id == "first" {
					panic("private")
				}
			})}
		}
		end := new(flowProbe)
		group := parallelGroup{branches: []parallelBranch{branch("first"), branch("second")}, next: end}
		group.Do(context.Background(), parent, body)
		if end.calls != 1 || parent.HasError != fail || parent.HTTPResultUnknown != fail || string(body.BodyPreserved["previous"]) != "shared" {
			t.Fatal("branch state escaped")
		}
		if fail {
			if len(body.BodyPreserved) != 1 || body.HttpStatusCode != 502 || body.GetBodyString() != "Parallel action failed." {
				t.Fatal("partial results")
			}
		} else if body.Headers["key"] != "initial" || string(body.BodyPreserved["first"]) != "first" || string(body.BodyPreserved["second"]) != "second" || body.GetBodyString() != "" {
			t.Fatal("wrong join")
		}
	}
}

func TestParallelGuards(t *testing.T) {
	for _, w := range []*contexts.WrenchContext{{HasError: true}, {HasCache: true}, {Unauthorized: true}} {
		end := new(flowProbe)
		g := parallelGroup{branches: []parallelBranch{{"a", branchFunc(func(*contexts.WrenchContext, *contexts.BodyContext) { t.Error("unexpected call") })}}, next: end}
		g.Do(context.Background(), w, new(contexts.BodyContext))
		if end.calls != 1 {
			t.Fatal("missing continuation")
		}
	}
}

func TestResponseSchemaCachedAndErrors(t *testing.T) {
	schemas, err := security.CompileSchemas([]map[string]any{{"id": "public", "type": "object", "properties": map[string]any{"id": map[string]any{"type": "integer"}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		status      int
		input, want string
	}{
		{200, `{"id":1,"private":2}`, `{"id":1}`}, {204, "", ""}, {205, "", ""}, {404, "missing", "missing"}, {500, "error", "error"},
	} {
		original := map[string]string{"ETag": "old", "Content-Length": "123", "X-Flow": "kept"}
		b := &contexts.BodyContext{Headers: original, HttpStatusCode: tc.status, CurrentBodyByteArray: []byte(tc.input)}
		end := new(flowProbe)
		h := responseSchemaHandler{schema: schemas["public"], project: true, next: end}
		h.Do(context.Background(), &contexts.WrenchContext{HasCache: true, Tracer: noop.NewTracerProvider().Tracer("test")}, b)
		if b.HttpStatusCode != tc.status || b.GetBodyString() != tc.want || end.calls != 1 || b.Headers["X-Flow"] != "kept" {
			t.Errorf("bad result: %+v", b)
		}
		if tc.status == 200 && (b.Headers["ETag"] != "" || b.Headers["Content-Length"] != "" || original["ETag"] != "old") {
			t.Error("stale or shared headers")
		}
	}
}
