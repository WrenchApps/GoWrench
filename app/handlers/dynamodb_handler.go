package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"
	"wrench/app"
	contexts "wrench/app/contexts"
	"wrench/app/manifest/action_settings"
	commands "wrench/app/manifest/action_settings/dynamodb_settings"
	"wrench/app/manifest/connection_settings"
	"wrench/app/startup/connections"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/smithy-go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type DynamoDbHandler struct {
	Next            Handler
	TableConnection *connections.DynamoDbTableConnection
	TableSettings   *connection_settings.DynamoDbTableSettings
	ActionSettings  *action_settings.ActionSettings
}

func (h *DynamoDbHandler) SetNext(next Handler) { h.Next = next }

func (h *DynamoDbHandler) Do(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) {
	if (!w.HasError || h.ActionSettings.RunEvenIfFlowHasError) && !w.HasCache && !w.Unauthorized {
		start := time.Now()
		opCtx, span := w.GetSpan(ctx, *h.ActionSettings)
		defer span.End()
		data, status, err := h.execute(w.OutboundContext(opCtx, span), w, b)
		if err != nil {
			var apiErr smithy.APIError
			if errors.As(err, &apiErr) && apiErr.ErrorCode() == "ValidationException" {
				status, err = 400, errors.New("invalid DynamoDB request")
			}
			w.SetHasError(span, "DynamoDB operation failed", err)
			data = []byte(err.Error())
			if status >= 500 {
				data = []byte("DynamoDB operation failed")
			}
			if !h.ActionSettings.ShouldPreserveBody() {
				b.ContentType = "text/plain"
			}
		} else if !h.ActionSettings.ShouldPreserveBody() {
			b.ContentType = "application/json"
		}
		b.HttpStatusCode = status
		b.SetBodyAction(h.ActionSettings, data)
		table := h.ActionSettings.DynamoDb.TableId
		if h.TableConnection != nil {
			table = h.TableConnection.TableName
		}
		app.DynamoDbDuration.Record(opCtx, time.Since(start).Seconds()*1000, metric.WithAttributes(
			attribute.Int("dynamodb_status_code", status),
			attribute.String("dynamodb_command", string(h.ActionSettings.DynamoDb.Command)),
			attribute.String("dynamodb_table_name", table)))
	}
	if h.Next != nil {
		h.Next.Do(ctx, w, b)
	}
}

func (h *DynamoDbHandler) execute(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) ([]byte, int, error) {
	if err := ctx.Err(); err != nil {
		return nil, 500, err
	}
	if h.TableConnection == nil || h.TableConnection.DynamoDbClient == nil || h.TableSettings == nil {
		return nil, 500, errors.New("DynamoDB table unavailable")
	}
	body, err := b.GetBody(h.ActionSettings)
	if err != nil {
		return nil, 500, err
	}
	switch h.ActionSettings.DynamoDb.Command {
	case commands.DynamoDbCommandCreate, commands.DynamoDbCommandUpdate, commands.DynamoDbCommandCreateOrUpdate:
		return h.writeItem(ctx, body)
	case commands.DynamoDbCommandList:
		return h.list(ctx, w, b, body)
	case commands.DynamoDbCommandGet, commands.DynamoDbCommandDelete:
		return h.readOrDelete(ctx, w, b)
	default:
		return nil, 500, errors.New("unknown DynamoDB command")
	}
}

// UseNumber keeps integer identifiers intact when encoding a JSON object for the SDK.
func decodeDocument(body []byte, dest any) error {
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	d.DisallowUnknownFields()
	if err := d.Decode(dest); err != nil {
		return errors.New("invalid DynamoDB document")
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("expected one JSON document")
	}
	return nil
}

func (h *DynamoDbHandler) writeItem(ctx context.Context, body []byte) ([]byte, int, error) {
	var doc map[string]any
	if err := decodeDocument(body, &doc); err != nil || doc == nil {
		return nil, 400, errors.New("expected a JSON object")
	}
	item, err := attributevalue.MarshalMap(doc)
	if err != nil {
		return nil, 400, errors.New("invalid DynamoDB item")
	}
	if err = h.validateKeys(item); err != nil {
		return nil, 400, err
	}

	// Apply the existence test to the exact primary key in the same write.
	input := &dynamodb.PutItemInput{TableName: aws.String(h.TableConnection.TableName), Item: item}
	command := h.ActionSettings.DynamoDb.Command
	status := 200
	switch command {
	case commands.DynamoDbCommandCreate:
		status = 201
		input.ConditionExpression = aws.String("attribute_not_exists(#pk)")
	case commands.DynamoDbCommandUpdate:
		input.ConditionExpression = aws.String("attribute_exists(#pk)")
	}
	if input.ConditionExpression != nil {
		input.ExpressionAttributeNames = map[string]string{"#pk": h.TableSettings.PartitionKeyName}
	}
	_, err = h.TableConnection.DynamoDbClient.PutItem(ctx, input)
	if err != nil {
		var conflict *types.ConditionalCheckFailedException
		if errors.As(err, &conflict) {
			if command == commands.DynamoDbCommandCreate {
				return nil, 409, errors.New("item already exists")
			}
			return nil, 404, errors.New("item not found")
		}
		return nil, 500, err
	}
	return body, status, nil
}

func (h *DynamoDbHandler) validateKeys(item map[string]types.AttributeValue) error {
	for _, name := range []string{h.TableSettings.PartitionKeyName, h.TableSettings.SortKeyName} {
		if name == "" {
			continue
		}
		switch v := item[name].(type) {
		case *types.AttributeValueMemberS:
			if v.Value != "" {
				continue
			}
		case *types.AttributeValueMemberN:
			continue
		}
		return fmt.Errorf("missing or invalid key %s", name)
	}
	return nil
}

func (h *DynamoDbHandler) resolveKey(w *contexts.WrenchContext, b *contexts.BodyContext) (map[string]types.AttributeValue, error) {
	k := h.ActionSettings.DynamoDb.Key
	if k == nil {
		return nil, errors.New("DynamoDB key required")
	}
	doc := map[string]any{h.TableSettings.PartitionKeyName: contexts.GetCalculatedValue(k.PartitionKeyValue, w, b, h.ActionSettings)}
	if name := h.TableSettings.SortKeyName; name != "" {
		doc[name] = contexts.GetCalculatedValue(k.SortKeyValue, w, b, h.ActionSettings)
	}
	item, err := attributevalue.MarshalMap(doc)
	if err != nil {
		return nil, errors.New("invalid DynamoDB key")
	}
	return item, h.validateKeys(item)
}

func (h *DynamoDbHandler) readOrDelete(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext) ([]byte, int, error) {
	key, err := h.resolveKey(w, b)
	if err != nil {
		return nil, 400, err
	}
	db := h.TableConnection.DynamoDbClient
	table := aws.String(h.TableConnection.TableName)
	if h.ActionSettings.DynamoDb.Command == commands.DynamoDbCommandDelete {
		out, err := db.DeleteItem(ctx, &dynamodb.DeleteItemInput{TableName: table, Key: key, ReturnValues: types.ReturnValueAllOld})
		if err != nil {
			return nil, 500, err
		}
		if len(out.Attributes) == 0 {
			return nil, 404, errors.New("item not exist")
		}
		return []byte("{}"), 200, nil
	}
	out, err := db.GetItem(ctx, &dynamodb.GetItemInput{TableName: table, Key: key, ConsistentRead: aws.Bool(true)})
	if err != nil {
		return nil, 500, err
	}
	if len(out.Item) == 0 {
		return nil, 404, errors.New("item not exist")
	}
	doc, err := decodeItem(out.Item)
	if err != nil {
		return nil, 500, err
	}
	return dynamoJSON(doc)
}

func dynamoJSON(v any) ([]byte, int, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, 500, err
	}
	return data, 200, nil
}

func decodeItem(item map[string]types.AttributeValue) (map[string]any, error) {
	var doc map[string]any
	err := attributevalue.UnmarshalMapWithOptions(item, &doc, func(o *attributevalue.DecoderOptions) { o.UseNumber = true })
	if err != nil {
		return nil, err
	}
	restoreNumbers(doc)
	return doc, nil
}

// The SDK's Number is a string alias. Encode it as a JSON number, including in nested values.
func restoreNumbers(value any) any {
	switch v := value.(type) {
	case attributevalue.Number:
		return json.Number(v)
	case map[string]any:
		for key, x := range v {
			v[key] = restoreNumbers(x)
		}
	case []any:
		for i, x := range v {
			v[i] = restoreNumbers(x)
		}
	case []attributevalue.Number:
		nums := make([]json.Number, len(v))
		for i, x := range v {
			nums[i] = json.Number(x)
		}
		return nums
	}
	return value
}
