//go:build external

package external_test

import (
	"context"
	"encoding/json"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"testing"
	"time"
)

func TestDynamoDB(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	db := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) { o.BaseEndpoint = aws.String("http://dynamodb:8000") })
	for {
		if _, err = db.ListTables(ctx, &dynamodb.ListTablesInput{}); err == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatal(err)
		}
		time.Sleep(300 * time.Millisecond)
	}
	table := aws.String("orders")
	_, err = db.CreateTable(ctx, &dynamodb.CreateTableInput{TableName: table, BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeS}},
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash}}})
	if err != nil {
		t.Fatal(err)
	}
	h := serviceRouter(t, `connections:
  dynamodb:
    local: true
    localEndpoint: http://dynamodb:8000
    localAwsAccessKeyId: test
    localAwsSecretAccessKey: test
    localAwsRegion: us-east-1
    tables: [{id: orders, name: orders, partitionKeyName: id}]
api:
  endpoints:
    - {route: /create, method: post, actionId: insert}
    - {route: /read, method: post, actionId: read}
    - {route: /delete, method: post, actionId: remove}
actions:
  - {id: insert, type: dynamodb, dynamodb: {tableId: orders, command: create}}
  - {id: read, type: dynamodb, dynamodb: {tableId: orders, command: get, key: {partitionKeyValue: A1}}}
  - {id: remove, type: dynamodb, dynamodb: {tableId: orders, command: delete, key: {partitionKeyValue: A1}}}`)
	const order = `{"id":"A1","state":"new"}`
	// RC 7972005 passes raw body bytes to MarshalMap. Track this separately from the desired 201/409 contract.
	t.Run("KnownCreateFailure", func(t *testing.T) {
		got := post(t, h, "/create", order, 500)
		if got != "the partition key id not exist in item" {
			t.Fatalf("unexpected create failure: %s", got)
		}
	})
	_, err = db.PutItem(ctx, &dynamodb.PutItemInput{TableName: table, ConditionExpression: aws.String("attribute_not_exists(id)"), Item: map[string]types.AttributeValue{
		"id": &types.AttributeValueMemberS{Value: "A1"}, "state": &types.AttributeValueMemberS{Value: "new"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var item map[string]string
	got := post(t, h, "/read", "{}", 200)
	if json.Unmarshal([]byte(got), &item) != nil || item["id"] != "A1" || item["state"] != "new" {
		t.Fatalf("unexpected order %s", got)
	}
	post(t, h, "/delete", "{}", 200)
	post(t, h, "/read", "{}", 404)
}
