package handlers

import (
	"context"
	"errors"
	"net/http"
	client "wrench/app/clients/http"
	contexts "wrench/app/contexts"
)

type HttpFirstHandler struct {
	Next               Handler
	MaxRequestBodySize int64
	StreamUpload       bool
}

func (httpFirst *HttpFirstHandler) Do(ctx context.Context, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {

	req := wrenchContext.Request
	reader := req.Body
	if limit := httpFirst.MaxRequestBodySize; limit > 0 {
		if req.ContentLength > limit {
			rejectBody(ctx, wrenchContext, bodyContext, http.StatusRequestEntityTooLarge)
			return
		}
		if !httpFirst.StreamUpload {
			reader = http.MaxBytesReader(*wrenchContext.ResponseWriter, reader, limit)
		}
	}
	body := []byte{}
	var err error
	if httpFirst.StreamUpload {
		bodyContext.StorageInput = reader
	} else if reader != http.NoBody {
		body, err = client.ReadBody(reader, req.ContentLength, httpFirst.MaxRequestBodySize)
	}
	if err != nil {
		status := http.StatusInternalServerError
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			status = http.StatusRequestEntityTooLarge
		}
		rejectBody(ctx, wrenchContext, bodyContext, status)
		return
	}

	bodyContext.SetBody(body)
	bodyContext.ContentType = "application/json"
	bodyContext.HttpStatusCode = 200

	if httpFirst.Next != nil {
		httpFirst.Next.Do(ctx, wrenchContext, bodyContext)
	}
}

// A partial request must never reach recovery actions or idempotency storage.
func rejectBody(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext, status int) {
	w.SetHasError2()
	b.ContentType = "text/plain"
	b.HttpStatusCode = status
	b.SetBody([]byte(http.StatusText(status)))
	new(HttpLastHandler).Do(ctx, w, b)
}

func (httpFirst *HttpFirstHandler) SetNext(next Handler) {
	httpFirst.Next = next
}
