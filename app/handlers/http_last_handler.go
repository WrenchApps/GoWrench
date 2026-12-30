package handlers

import (
	"context"
	"io"
	"net/http"
	contexts "wrench/app/contexts"
)

type HttpLastHandler struct {
	Next Handler
}

func (httpLast *HttpLastHandler) Do(ctx context.Context, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {
	var w = *wrenchContext.ResponseWriter

	header := w.Header()
	header.Set("Content-Type", bodyContext.ContentType)

	if bodyContext.Headers != nil {
		for key, value := range bodyContext.Headers {
			header.Set(key, value)
		}
	}

	for name, value := range wrenchContext.SecurityHeaders {
		header.Set(name, value)
	}
	w.WriteHeader(bodyContext.HttpStatusCode)
	if bodyContext.ResponseStream != nil {
		// Once headers are sent a gateway error cannot replace the status.
		// Abort on truncation so the caller never sees a successful end of stream.
		writer := streamWriter{ResponseWriter: w}
		if _, err := io.Copy(writer, bodyContext.ResponseStream); err != nil {
			wrenchContext.StreamFailed = true
			wrenchContext.SetHasError2()
			panic(http.ErrAbortHandler)
		}
	} else {
		w.Write(bodyContext.GetCurrentBody())
	}

	if httpLast.Next != nil {
		httpLast.Next.Do(ctx, wrenchContext, bodyContext)
	}
}

func (httpLast *HttpLastHandler) SetNext(next Handler) {
	httpLast.Next = next
}

type streamWriter struct{ http.ResponseWriter }

func (w streamWriter) Write(p []byte) (int, error) {
	n, err := w.ResponseWriter.Write(p)
	if err == nil {
		if f, ok := w.ResponseWriter.(http.Flusher); ok {
			f.Flush()
		}
	}
	return n, err
}
