package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	contexts "wrench/app/contexts"
	settings "wrench/app/manifest/action_settings"
	"wrench/storage"
)

type ObjectStorageHandler struct {
	Action         *settings.ActionSettings
	Store          storage.Storage
	Next           Handler
	directDownload bool
	uploadLimit    int64
}

func (h *ObjectStorageHandler) SetNext(next Handler) { h.Next = next }

func (h *ObjectStorageHandler) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	blocked := w.HasCache || w.Unauthorized || b.HttpStatusCode == 429 || b.HttpStatusCode == 401 || b.HttpStatusCode == 403 || b.HttpStatusCode == 409
	if !blocked && (!w.HasError || h.Action.RunEvenIfFlowHasError) {
		opCtx, span := w.GetSpan(ctx, *h.Action)
		opCtx = w.OutboundContext(opCtx, span)
		data, content, err := h.execute(opCtx, w, b)
		if stream, ok := b.ResponseStream.(io.Closer); ok && h.directDownload {
			defer stream.Close()
		}
		if err != nil {
			status := storageStatus(err)
			b.Headers = nil
			b.ContentType = "text/plain"
			w.SetHasError3(span, http.StatusText(status), errors.New(http.StatusText(status)), status, b)
		} else {
			b.SetBodyAction(h.Action, data)
			if !h.Action.ShouldPreserveBody() {
				b.ContentType = content
				b.HttpStatusCode = http.StatusOK
				if h.Action.ObjectStorage.Operation == "get" {
					b.SetHeader("X-Content-Type-Options", "nosniff")
					b.SetHeader("Content-Disposition", "attachment")
				}
			}
		}
		span.End()
	}
	if h.Next != nil {
		h.Next.Do(ctx, w, b)
	}
}
func storageStatus(err error) int {
	switch {
	case errors.Is(err, storage.ErrInvalid):
		return 400
	case errors.Is(err, storage.ErrNotFound):
		return 404
	case errors.Is(err, storage.ErrDenied):
		return 403
	case errors.Is(err, storage.ErrTooLarge):
		return 413
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return 504
	default:
		return 503
	}
}
func (h *ObjectStorageHandler) execute(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) ([]byte, string, error) {
	if h.Store == nil {
		return nil, "", storage.ErrUnavailable
	}
	o := h.Action.ObjectStorage
	resolve := func(expr string, optional bool) (string, error) {
		base, token, dynamic := strings.Cut(expr, "{{")
		if !dynamic {
			return expr, nil
		}
		value := contexts.GetCalculatedValue("{{"+token, w, b, h.Action)
		if optional && (value == nil || value == "") {
			return "", nil
		}
		v, ok := value.(string)
		if !ok || strings.Contains(v, "{{") || v == "" {
			return "", storage.ErrInvalid
		}
		return base + v, nil
	}
	key, err := resolve(o.Key, false)
	if err != nil {
		return nil, "", err
	}
	var result any
	switch o.Operation {
	case "put":
		r := b.StorageInput
		content := b.ContentType
		if r == nil {
			data, e := b.GetBody(h.Action)
			if e != nil {
				return nil, "", storage.ErrInvalid
			}
			r = bytes.NewReader(data)
		}
		if w.Request != nil && w.Endpoint != nil && w.Endpoint.ActionID == h.Action.Id && h.Action.Trigger == nil {
			content = w.Request.Header.Get("Content-Type")
		}
		limit := o.SizeLimit()
		if h.uploadLimit > 0 {
			limit = min(limit, h.uploadLimit)
		}
		err = h.Store.Put(ctx, key, r, storage.PutOptions{MaxBytes: limit, ContentType: content})
		result = map[string]string{"key": key}
	case "get":
		return h.download(ctx, b, key, o.SizeLimit())
	case "stat":
		result, err = h.Store.Stat(ctx, key)
	case "exists":
		var found bool
		found, err = h.Store.Exists(ctx, key)
		result = map[string]bool{"exists": found}
	case "delete":
		err = h.Store.Delete(ctx, key)
		result = map[string]string{"key": key}
	case "list":
		prefix, e := resolve(o.Prefix, false)
		if e != nil {
			return nil, "", e
		}
		after, e := resolve(o.After, true)
		if e != nil {
			return nil, "", e
		}
		result, err = h.Store.List(ctx, storage.ListOptions{Prefix: prefix, After: after, Limit: o.Limit})
	default:
		return nil, "", storage.ErrInvalid
	}
	if err != nil {
		return nil, "", err
	}
	data, err := json.Marshal(result)
	return data, "application/json", err
}

func (h *ObjectStorageHandler) download(ctx context.Context, b *contexts.BodyContext, key string, max int64) ([]byte, string, error) {
	r, m, err := h.Store.Get(ctx, key)
	if err != nil {
		return nil, "", err
	}
	if m.Size > max || m.Size < 0 {
		r.Close()
		return nil, "", storage.ErrTooLarge
	}
	if _, last := h.Next.(*HttpLastHandler); last && !h.Action.ShouldPreserveBody() && h.directDownload {
		b.ResponseStream = r
		return nil, m.ContentType, nil
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, max))
	return data, m.ContentType, err
}
