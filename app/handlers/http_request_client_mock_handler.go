package handlers

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	contexts "wrench/app/contexts"
	settings "wrench/app/manifest/action_settings"
)

type HttpRequestClientMockHandler struct {
	Next           Handler
	ActionSettings *settings.ActionSettings
}

func (handler *HttpRequestClientMockHandler) Do(ctx context.Context, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {

	if (!wrenchContext.HasError || handler.ActionSettings.RunEvenIfFlowHasError) &&
		!wrenchContext.HasCache &&
		!wrenchContext.Unauthorized {

		ctx2, span := wrenchContext.GetSpan(ctx, *handler.ActionSettings)
		defer span.End()
		ctx = ctx2

		if !handler.ActionSettings.Http.Mock.MirrorBody {
			bodyContext.SetBodyAction(handler.ActionSettings, []byte(handler.ActionSettings.Http.Mock.Body))
		}

		if len(handler.ActionSettings.Http.Mock.ContentType) > 0 {
			bodyContext.ContentType = handler.ActionSettings.Http.Mock.ContentType
		}

		httpStatusCode, err := handler.getResponseStatusCode(wrenchContext, bodyContext)
		if err != nil {
			bodyContext.Headers = nil
			bodyContext.ContentType = "text/plain"
			wrenchContext.SetHasError3(span, "Invalid mock status code", err, 500, bodyContext)
		} else {
			bodyContext.HttpStatusCode = httpStatusCode
			bodyContext.Headers = maps.Clone(handler.ActionSettings.Http.Mock.Headers)
		}
	}

	if handler.Next != nil {
		handler.Next.Do(ctx, wrenchContext, bodyContext)
	}
}

func (handlerMock *HttpRequestClientMockHandler) getResponseStatusCode(wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) (int, error) {
	mock := handlerMock.ActionSettings.Http.Mock
	if mock.MirrorBody && mock.StatusCode == "" {
		return bodyContext.HttpStatusCode, nil
	}
	statusCode := contexts.GetCalculatedValue(mock.StatusCode, wrenchContext, bodyContext, handlerMock.ActionSettings)
	statusCodeInt, err := strconv.Atoi(fmt.Sprintf("%v", statusCode))
	if err != nil || statusCodeInt < 100 || statusCodeInt > 999 {
		return 0, fmt.Errorf("invalid HTTP mock status")
	}
	return statusCodeInt, nil
}

func (handlerMock *HttpRequestClientMockHandler) SetNext(handler Handler) {
	handlerMock.Next = handler
}
