package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

		var err error
		var errMsg string

		isArray := bodyContext.IsArray()

		if isArray {
			currentBodyContextArray := decodeContract[[]map[string]any](bodyContext.CurrentBodyByteArray, handler.ContractMap.Math != nil)
			lenArrayBody := len(currentBodyContextArray)
			if lenArrayBody > 0 {
				resultCurrentBodyContext := make([]map[string]interface{}, lenArrayBody)
				for i, currentBodyContext := range currentBodyContextArray {
					if len(handler.ContractMap.Sequence) > 0 {
						currentBodyContext, err, errMsg = handler.doSequency(wrenchContext, bodyContext, currentBodyContext)
					} else {
						currentBodyContext, err, errMsg = handler.doDefault(wrenchContext, bodyContext, currentBodyContext)
					}

					if err != nil {
						break
					}

					resultCurrentBodyContext[i] = currentBodyContext
				}
				if err == nil {
					bodyContext.SetArrayMapObject(resultCurrentBodyContext)
				}
			}

		} else {
			currentBodyContext := decodeContract[map[string]any](bodyContext.CurrentBodyByteArray, handler.ContractMap.Math != nil)

			if len(handler.ContractMap.Sequence) > 0 {
				currentBodyContext, err, errMsg = handler.doSequency(wrenchContext, bodyContext, currentBodyContext)
			} else {
				currentBodyContext, err, errMsg = handler.doDefault(wrenchContext, bodyContext, currentBodyContext)
			}
			if err == nil {
				bodyContext.SetMapObject(currentBodyContext)
			}
		}

		if err != nil {
			handler.setHasError(span, errMsg, err, 500, wrenchContext, bodyContext)
		}
	}

	if handler.Next != nil {
		handler.Next.Do(ctx, wrenchContext, bodyContext)
	}
}

func (handler *HttpContractMapHandler) doDefault(wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext, currentBodyContext map[string]interface{}) (map[string]interface{}, error, string) {

	var err error

	if handler.ContractMap.Rename != nil {
		currentBodyContext = json_map.RenameProperties(currentBodyContext, handler.ContractMap.Rename)
	}

	if handler.ContractMap.New != nil {
		currentBodyContext = contexts.CreatePropertiesInterpolationValue(
			currentBodyContext,
			handler.ContractMap.New,
			wrenchContext,
			bodyContext,
			handler.ActionSettings)
	}

	if handler.ContractMap.Duplicate != nil {
		currentBodyContext = json_map.DuplicatePropertiesValue(currentBodyContext, handler.ContractMap.Duplicate)
	}

	if handler.ContractMap.Remove != nil {
		currentBodyContext = json_map.RemoveProperties(currentBodyContext, handler.ContractMap.Remove)
	}

	if handler.ContractMap.Parse != nil {
		currentBodyContext = contexts.ParseValues(currentBodyContext, handler.ContractMap.Parse)
	}

	if handler.ContractMap.Format != nil {
		currentBodyContext, err = contexts.FormatValues(currentBodyContext, handler.ContractMap.Format)
		if err != nil {
			return nil, err, "Failed to format values."
		}
	}

	if handler.ContractMap.Math != nil {
		currentBodyContext, err = contexts.ApplyMathOperations(currentBodyContext, handler.ContractMap.Math)
		if err != nil {
			return nil, err, "Failed to apply math operations."
		}
	}

	if handler.ContractMap.Concatenate != nil {
		currentBodyContext = contexts.ConcatenatePropertiesOrValues(currentBodyContext, handler.ContractMap.Concatenate, wrenchContext, bodyContext)
	}

	return currentBodyContext, nil, ""
}

func (handler *HttpContractMapHandler) doSequency(wrenchContext *contexts.WrenchContext, bodyContext *contexts.BodyContext, currentBodyContext map[string]interface{}) (map[string]interface{}, error, string) {
	var err error

	for _, action := range handler.ContractMap.Sequence {
		if action == "rename" {
			currentBodyContext = json_map.RenameProperties(currentBodyContext, handler.ContractMap.Rename)
		} else if action == "new" {
			currentBodyContext = contexts.CreatePropertiesInterpolationValue(
				currentBodyContext,
				handler.ContractMap.New,
				wrenchContext,
				bodyContext,
				handler.ActionSettings)
		} else if action == "remove" {
			currentBodyContext = json_map.RemoveProperties(currentBodyContext, handler.ContractMap.Remove)
		} else if action == "duplicate" {
			currentBodyContext = json_map.DuplicatePropertiesValue(currentBodyContext, handler.ContractMap.Duplicate)
		} else if action == "parse" {
			currentBodyContext = contexts.ParseValues(currentBodyContext, handler.ContractMap.Parse)
		} else if action == "format" {
			currentBodyContext, err = contexts.FormatValues(currentBodyContext, handler.ContractMap.Format)
			if err != nil {
				return nil, err, "Failed to format values."
			}
		} else if action == "math" {
			currentBodyContext, err = contexts.ApplyMathOperations(currentBodyContext, handler.ContractMap.Math)
			if err != nil {
				return nil, err, "Failed to apply math operations."
			}
		} else if action == "concatenate" {
			currentBodyContext = contexts.ConcatenatePropertiesOrValues(currentBodyContext, handler.ContractMap.Concatenate, wrenchContext, bodyContext)
		}
	}

	return currentBodyContext, nil, ""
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
func decodeContract[T any](data []byte, exact bool) (out T) {
	var zero T
	if !exact {
		if json.Unmarshal(data, &out) != nil {
			return zero
		}
		return out
	}
	if !json.Valid(data) {
		return zero
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if d.Decode(&out) != nil {
		return zero
	}
	return out
}
