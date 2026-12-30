package handlers

import (
	"context"
	"maps"
	"net/http"
	"strings"
	"wrench/app/contexts"
	"wrench/app/manifest/security"
)

type responseSchemaHandler struct {
	schema  *security.Schema
	project bool
	next    Handler
}

func (h *responseSchemaHandler) SetNext(n Handler) { h.next = n }
func (h *responseSchemaHandler) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	status := b.HttpStatusCode
	// Also check successful cached receipts created before a contract changed.
	if !w.Unauthorized && status >= 200 && status < 300 && status != 204 && status != 205 {
		_, span := w.GetSpan2(ctx, "response.schema")
		data, err := h.schema.Response(b.GetCurrentBody(), h.project)
		if err != nil {
			b.Headers = nil
			b.ContentType = "application/json"
			w.SetHasError3(span, `{"message":"Response validation failed"}`, err, http.StatusBadGateway, b)
		} else if h.project {
			b.SetBody(data)
			b.ContentType = "application/json"
			// Entity metadata from the original payload no longer describes the result.
			b.Headers = maps.Clone(b.Headers)
			for name := range b.Headers {
				switch strings.ToLower(name) {
				case "content-type", "content-length", "content-encoding", "etag", "content-md5", "digest", "content-digest", "repr-digest", "content-range", "last-modified":
					delete(b.Headers, name)
				}
			}
		}
		span.End()
	}
	h.next.Do(ctx, w, b)
}
