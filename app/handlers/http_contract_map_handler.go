package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	contexts "wrench/app/contexts"
	"wrench/app/json_map"
	settings "wrench/app/manifest/action_settings"
	"wrench/app/manifest/contract_settings/maps"

	"go.opentelemetry.io/otel/trace"
)

type HttpContractMapHandler struct {
	Next           Handler
	ContractMap    *maps.ContractMapSetting
	ActionSettings *settings.ActionSettings
}

func (handler *HttpContractMapHandler) Do(ctx context.Context, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {

	if (!wrenchContext.HasError || handler.ActionSettings.RunEvenIfFlowHasError) &&
		!wrenchContext.HasCache &&
		!wrenchContext.Unauthorized {

		spanDisplay := fmt.Sprintf("contract.maps.%v", handler.ContractMap.Id)
		ctxSpan, span := wrenchContext.GetSpan2(ctx, spanDisplay)
		ctx = ctxSpan
		defer span.End()

		if msg, err := handler.transform(wrenchContext, bodyContext); err != nil {
			handler.setHasError(span, msg, fmt.Errorf("contract.maps[%s]: %w", handler.ContractMap.Id, err), 500, wrenchContext, bodyContext)
		}
	}
	if handler.Next != nil {
		handler.Next.Do(ctx, wrenchContext, bodyContext)
	}
}

const mapFailure = "Failed to apply contract map."

func (h *HttpContractMapHandler) transform(w *contexts.WrenchContext, b *contexts.BodyContext) (string, error) {
	m := h.ContractMap
	data := bytes.TrimSpace(b.CurrentBodyByteArray)
	var body any
	decoder := json.NewDecoder(bytes.NewReader(data))
	if m.Math != nil || m.Operations != nil {
		decoder.UseNumber()
	}
	if !json.Valid(data) || decoder.Decode(&body) != nil {
		return mapFailure, fmt.Errorf("invalid JSON")
	}
	order := m.Sequence
	if order == nil && m.Operations == nil {
		order = m.Configured()
	}
	apply := func(v *any) (string, error) {
		obj, ok := (*v).(map[string]any)
		if !ok {
			return mapFailure, fmt.Errorf("expected object")
		}
		if m.Operations != nil {
			return mapFailure, contexts.ApplyOperations(obj, m.Operations, w, b, h.ActionSettings)
		}
		out, msg, err := h.legacy(obj, order, w, b)
		*v = out
		return msg, err
	}
	if items, ok := body.([]any); ok {
		if len(items) == 0 {
			return "", nil
		}
		for i := range items {
			if msg, err := apply(&items[i]); err != nil {
				return msg, fmt.Errorf("item[%d]: %w", i, err)
			}
		}
	} else if msg, err := apply(&body); err != nil {
		return msg, err
	}
	// Publish only after all items and the final encoding succeed.
	out, err := json.Marshal(body)
	if err != nil {
		return mapFailure, fmt.Errorf("cannot encode transformed JSON")
	}
	b.SetBody(out)
	return "", nil
}

func (h *HttpContractMapHandler) legacy(obj map[string]any, order []string, w *contexts.WrenchContext, b *contexts.BodyContext) (map[string]any, string, error) {
	m := h.ContractMap
	for _, step := range order {
		switch step {
		case "rename":
			obj = json_map.RenameProperties(obj, m.Rename)
		case "new":
			obj = contexts.CreatePropertiesInterpolationValue(obj, m.New, w, b, h.ActionSettings)
		case "duplicate":
			obj = json_map.DuplicatePropertiesValue(obj, m.Duplicate)
		case "remove":
			obj = json_map.RemoveProperties(obj, m.Remove)
		case "parse":
			obj = contexts.ParseValues(obj, m.Parse)
		case "format":
			for _, rule := range m.Format.Date {
				var err error
				obj, err = contexts.FormatValues(obj, &maps.FormatSettings{Date: []string{rule}})
				if err != nil {
					field, _, _ := strings.Cut(rule, ":")
					return nil, "Failed to format values.", fmt.Errorf("format field %q: invalid date", field)
				}
			}
		case "math":
			var err error
			obj, err = contexts.ApplyMathOperations(obj, m.Math)
			if err != nil {
				return nil, "Failed to apply math operations.", fmt.Errorf("math: %w", err)
			}
		case "concatenate":
			obj = contexts.ConcatenatePropertiesOrValues(obj, m.Concatenate, w, b)
		}
	}
	return obj, "", nil
}

func (handler *HttpContractMapHandler) SetNext(next Handler) {
	handler.Next = next
}

func (handler *HttpContractMapHandler) setHasError(span trace.Span, msg string, err error, httpStatusCode int, wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext) {
	wrenchContext.SetHasError(span, msg, err)
	bodyContext.ContentType = "text/plain"
	bodyContext.HttpStatusCode = httpStatusCode
	bodyContext.SetBody([]byte(msg))
}
