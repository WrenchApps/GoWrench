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

	w.WriteHeader(bodyContext.HttpStatusCode)
	if bodyContext.StorageOutput != nil {
		defer bodyContext.StorageOutput.Close()
		if _, err := io.Copy(w, bodyContext.StorageOutput); err != nil {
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
