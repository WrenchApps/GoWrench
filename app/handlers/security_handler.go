package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"
	"wrench/app/contexts"
	"wrench/app/manifest/security"
)

const forwardedForHeader = "X-Forwarded-For"

type boundaryHandler struct {
	next          Handler
	rule          *security.Rule
	prefix, route string
}

func (h *boundaryHandler) SetNext(n Handler) { h.next = n }

func (h *boundaryHandler) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	p := h.rule
	w.SecurityHeaders = p.Headers
	w.MaskedTraceTags = p.MaskTags
	if p.Audit {
		defer func() {
			slog.InfoContext(ctx, "gateway decision", "policy", p.ID, "route", h.route, "method", w.Request.Method, "status", b.HttpStatusCode, "consumer", w.ConsumerID)
		}()
	}
	req := w.Request
	hdr := req.Header
	client, allowed := p.Client(req.RemoteAddr, strings.Join(hdr.Values(forwardedForHeader), ","), singleHeader(hdr, "X-Country-Code"))
	if !allowed {
		denyGateway(ctx, w, b, 403)
		return
	}
	w.ClientIP = client
	// Never let the inbound propagation prefix bypass an identity boundary.
	prefix := strings.ToLower(h.prefix)
	for k := range hdr {
		name := strings.ToLower(k)
		if strings.HasPrefix(name, prefix) {
			target := strings.TrimPrefix(name, prefix)
			if !slices.ContainsFunc(p.Propagate, func(v string) bool { return strings.EqualFold(v, target) }) || slices.ContainsFunc(p.Remove, func(v string) bool { return strings.EqualFold(v, target) }) {
				delete(hdr, k)
			}
		}
	}
	for _, k := range p.Remove {
		hdr.Del(k)
	}
	hdr.Del("X-Country-Code")
	hdr.Del("Forwarded")
	hdr.Del("X-Real-IP")
	hdr.Del(forwardedForHeader)
	if client != "" {
		hdr.Set(forwardedForHeader, client)
	}
	h.next.Do(ctx, w, b)
}

func singleHeader(h http.Header, key string) string {
	v := h.Values(key)
	if len(v) != 1 {
		return ""
	}
	return v[0]
}

func denyGateway(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext, status int) {
	w.SetUnauthorized()
	rejectBody(ctx, w, b, status)
}

type policyHandler struct {
	next Handler
	rule *security.Rule
}

func (h *policyHandler) SetNext(n Handler) { h.next = n }

func (h *policyHandler) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	if w.HasError || w.Unauthorized {
		new(HttpLastHandler).Do(ctx, w, b)
		return
	}
	if status := h.check(w, b); status != 0 {
		denyGateway(ctx, w, b, status)
		return
	}
	h.next.Do(ctx, w, b)
}

func (h *policyHandler) check(w *contexts.WrenchContext, b *contexts.BodyContext) int {
	p := h.rule
	r := w.Request
	if p.APIKey != nil {
		id, status := p.Authenticate(singleHeader(r.Header, "X-API-Key"), time.Now())
		r.Header.Del("X-API-Key")
		if status != 0 {
			return status
		}
		w.ConsumerID = id
	}
	if p.Replay != nil {
		if status := checkReplay(r, b.GetCurrentBody(), p.Replay, time.Now(), claimNonce); status != 0 {
			return status
		}
	}
	return checkServices(decisionClient, p, w, b)
}

type schemaHandler struct {
	schema *security.Schema
	next   Handler
}

func (h *schemaHandler) SetNext(n Handler) { h.next = n }

func (h *schemaHandler) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	if w.HasError || w.Unauthorized {
		new(HttpLastHandler).Do(ctx, w, b)
		return
	}
	if failures := h.schema.Validate(b.GetCurrentBody()); len(failures) > 0 {
		w.SetHasError2()
		b.HttpStatusCode = 400
		b.ContentType = "application/json"
		payload, _ := json.Marshal(map[string]any{"message": "Request validation failed", "errors": failures})
		b.SetBody(payload)
		new(HttpLastHandler).Do(ctx, w, b)
		return
	}
	h.next.Do(ctx, w, b)
}
