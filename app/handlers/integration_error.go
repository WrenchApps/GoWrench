package handlers

import (
	"errors"
	"go.opentelemetry.io/otel/trace"
	"wrench/app/contexts"
	"wrench/app/manifest/action_settings"
)

// Only fixed public messages belong here. SDK errors may contain credentials.
func integrationError(w *contexts.WrenchContext, b *contexts.BodyContext, span trace.Span, status int, message string, action *action_settings.ActionSettings) {
	b.Headers = nil
	b.HttpStatusCode = status
	b.ContentType = "text/plain"
	if action != nil {
		b.SetBodyAction(action, []byte(message))
	} else {
		b.SetBody([]byte(message))
	}
	w.SetHasError(span, message, errors.New(message))
}
