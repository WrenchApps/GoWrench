package handlers

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	contexts "wrench/app/contexts"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type dynamoPageRequest struct {
	Limit    int32          `json:"limit"`
	StartKey map[string]any `json:"startKey"`
}

type dynamoPage struct {
	Items   []map[string]any `json:"items"`
	NextKey map[string]any   `json:"nextKey,omitempty"`
}

func (h *DynamoDbHandler) list(ctx context.Context, w *contexts.WrenchContext, b *contexts.BodyContext, body []byte) ([]byte, int, error) {
	page := dynamoPageRequest{Limit: 100}
	if len(bytes.TrimSpace(body)) > 0 {
		if err := decodeDocument(body, &page); err != nil || bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
			return nil, 400, errors.New("invalid list request")
		}
	}
	if page.Limit < 1 || page.Limit > 100 {
		return nil, 400, errors.New("limit must be between 1 and 100")
	}
	var start map[string]types.AttributeValue
	if page.StartKey != nil {
		count := 1
		if h.TableSettings.SortKeyName != "" {
			count++
		}
		var err error
		start, err = attributevalue.MarshalMap(page.StartKey)
		if err != nil || len(start) != count || h.validateKeys(start) != nil {
			return nil, 400, errors.New("invalid startKey")
		}
	}
	var partition types.AttributeValue
	if k := h.ActionSettings.DynamoDb.Key; k != nil {
		// A configured partition must never fall back to a table scan.
		v := contexts.GetCalculatedValue(k.PartitionKeyValue, w, b, h.ActionSettings)
		value, err := attributevalue.Marshal(v)
		if err != nil || v == nil || v == "" || k.SortKeyValue != "" {
			return nil, 400, errors.New("invalid list partition key")
		}
		if start != nil && !reflect.DeepEqual(start[h.TableSettings.PartitionKeyName], value) {
			return nil, 400, errors.New("startKey must match the requested partition")
		}
		partition = value
	}
	items, last, err := h.fetchPage(ctx, partition, page.Limit, start)
	if err != nil {
		return nil, 500, err
	}
	result := dynamoPage{Items: make([]map[string]any, 0, len(items))}
	for _, item := range items {
		doc, err := decodeItem(item)
		if err != nil {
			return nil, 500, err
		}
		result.Items = append(result.Items, doc)
	}
	if len(last) > 0 {
		result.NextKey, err = decodeItem(last)
		if err != nil {
			return nil, 500, err
		}
	}
	return dynamoJSON(result)
}

func (h *DynamoDbHandler) fetchPage(ctx context.Context, partition types.AttributeValue, limit int32, start map[string]types.AttributeValue) ([]map[string]types.AttributeValue, map[string]types.AttributeValue, error) {
	db := h.TableConnection.DynamoDbClient
	table := aws.String(h.TableConnection.TableName)
	if partition == nil {
		out, err := db.Scan(ctx, &dynamodb.ScanInput{TableName: table, Limit: &limit, ExclusiveStartKey: start})
		if err != nil {
			return nil, nil, err
		}
		return out.Items, out.LastEvaluatedKey, nil
	}
	out, err := db.Query(ctx, &dynamodb.QueryInput{
		TableName: table, Limit: &limit, ExclusiveStartKey: start,
		KeyConditionExpression:    aws.String("#pk = :pk"),
		ExpressionAttributeNames:  map[string]string{"#pk": h.TableSettings.PartitionKeyName},
		ExpressionAttributeValues: map[string]types.AttributeValue{":pk": partition},
	})
	if err != nil {
		return nil, nil, err
	}
	return out.Items, out.LastEvaluatedKey, nil
}
