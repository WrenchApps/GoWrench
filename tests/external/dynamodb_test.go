//go:build external

package external_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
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
	_, err = db.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String("events"), BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{{AttributeName: aws.String("owner"), AttributeType: types.ScalarAttributeTypeS}, {AttributeName: aws.String("date"), AttributeType: types.ScalarAttributeTypeS}},
		KeySchema:            []types.KeySchemaElement{{AttributeName: aws.String("owner"), KeyType: types.KeyTypeHash}, {AttributeName: aws.String("date"), KeyType: types.KeyTypeRange}},
	})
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
    tables:
      - {id: orders, name: orders, partitionKeyName: id}
      - {id: events, name: events, partitionKeyName: owner, sortKeyName: date}
api:
  endpoints:
    - {route: /event, method: post, actionId: event}
    - {route: /partition, method: post, actionId: partition}
    - {route: /missing, method: post, actionId: missing}
    - {route: /events, method: post, actionId: events}
    - {route: /flow, method: post, flowActionId: [prepare, persist]}
    - {route: /create, method: post, actionId: insert}
    - {route: /update, method: post, actionId: update}
    - {route: /upsert, method: post, actionId: upsert}
    - {route: /list, method: post, actionId: list}
    - {route: /read, method: post, actionId: read}
    - {route: /delete, method: post, actionId: remove}
actions:
  - {id: event, type: dynamodb, dynamodb: {tableId: events, command: create}}
  - {id: partition, type: dynamodb, dynamodb: {tableId: events, command: list, key: {partitionKeyValue: A}}}
  - {id: missing, type: dynamodb, dynamodb: {tableId: events, command: list, key: {partitionKeyValue: "{{wrenchContext.request.headers.X-Owner}}"}}}
  - {id: events, type: dynamodb, dynamodb: {tableId: events, command: list}}
  - id: prepare
    type: httpRequestMock
    body: {preserveCurrentBody: true}
    http: {mock: {statusCode: 200, body: '{"id":"flow"}'}}
  - id: persist
    type: dynamodb
    body: {use: "{{bodyContext.actions.prepare}}"}
    dynamodb: {tableId: orders, command: create}
  - {id: update, type: dynamodb, dynamodb: {tableId: orders, command: update}}
  - {id: upsert, type: dynamodb, dynamodb: {tableId: orders, command: createOrUpdate}}
  - {id: list, type: dynamodb, dynamodb: {tableId: orders, command: list}}
  - {id: insert, type: dynamodb, dynamodb: {tableId: orders, command: create}}
  - {id: read, type: dynamodb, dynamodb: {tableId: orders, command: get, key: {partitionKeyValue: A1}}}
  - {id: remove, type: dynamodb, dynamodb: {tableId: orders, command: delete, key: {partitionKeyValue: A1}}}`)
	const order = `{"id":"A1","state":"new"}`
	t.Run("CanceledWrite", func(t *testing.T) {
		canceled, stop := context.WithCancel(ctx)
		stop()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(canceled, "POST", "/create", strings.NewReader(order)))
		if w.Code != 500 {
			t.Fatalf("canceled write returned %d", w.Code)
		}
		post(t, h, "/read", "{}", 404)
	})
	t.Run("Writes", func(t *testing.T) {
		if got := post(t, h, "/list", "{}", 200); got != `{"items":[]}` {
			t.Fatal(got)
		}
		post(t, h, "/update", order, 404)
		if got := post(t, h, "/create", order, 201); got != order {
			t.Fatal(got)
		}
		post(t, h, "/create", `{"id":"A1","state":"duplicate"}`, 409)
		if got := post(t, h, "/read", "{}", 200); got != order {
			t.Fatal(got)
		}
		const replacement = `{"id":"A1","nested":{"n":9007199254740993},"values":[true,null,2.5]}`
		post(t, h, "/update", replacement, 200)
		if got := post(t, h, "/read", "{}", 200); got != replacement {
			t.Fatal(got)
		}
		post(t, h, "/upsert", order, 200)
		if got := post(t, h, "/read", "{}", 200); got != order {
			t.Fatal(got)
		}
		post(t, h, "/upsert", `{"id":"B2"}`, 200)
	})
	t.Run("Pages", func(t *testing.T) {
		var page struct {
			Items   []map[string]string
			NextKey json.RawMessage
		}
		got := post(t, h, "/list", `{"limit":1}`, 200)
		if json.Unmarshal([]byte(got), &page) != nil || len(page.Items) != 1 || len(page.NextKey) == 0 {
			t.Fatal(got)
		}
		first := page.Items[0]["id"]
		got = post(t, h, "/list", fmt.Sprintf(`{"startKey":%s}`, page.NextKey), 200)
		page.NextKey = nil
		if json.Unmarshal([]byte(got), &page) != nil || len(page.Items) != 1 || len(page.NextKey) != 0 {
			t.Fatal(got)
		}
		second := page.Items[0]["id"]
		if !(first == "A1" && second == "B2" || first == "B2" && second == "A1") {
			t.Fatal(first, second)
		}
	})
	t.Run("InvalidInput", func(t *testing.T) {
		post(t, h, "/create", `{"id":123}`, 400)
		for _, bad := range []string{"", "[]", "null", "{", "{}", "{}{}", `{"id":null}`, `{"id":false}`, `{"id":""}`} {
			post(t, h, "/upsert", bad, 400)
		}
		for _, bad := range []string{`{"limit":-1}`, `{"limit":101}`, `{"startKey":{"wrong":"A1"}}`, `{"filter":true}`} {
			post(t, h, "/list", bad, 400)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		post(t, h, "/delete", "{}", 200)
		post(t, h, "/read", "{}", 404)
		post(t, h, "/delete", "{}", 404)
	})
	t.Run("CompositeKey", func(t *testing.T) {
		post(t, h, "/event", `{"owner":"A"}`, 400)
		for _, event := range []string{`{"owner":"A","date":"01"}`, `{"owner":"A","date":"02"}`, `{"owner":"B","date":"01"}`} {
			post(t, h, "/event", event, 201)
			post(t, h, "/event", event, 409)
		}
		got := post(t, h, "/partition", "{}", 200)
		if got != `{"items":[{"date":"01","owner":"A"},{"date":"02","owner":"A"}]}` {
			t.Fatal(got)
		}
		post(t, h, "/events", `{"startKey":{"owner":"A"}}`, 400)
		post(t, h, "/missing", "{}", 400)
		post(t, h, "/partition", `{"startKey":{"owner":"B","date":"01"}}`, 400)
		if got := post(t, h, "/partition", `{"startKey":{"owner":"A","date":"01"}}`, 200); got != `{"items":[{"date":"02","owner":"A"}]}` {
			t.Fatal(got)
		}
	})
	t.Run("PreservedBody", func(t *testing.T) {
		if got := post(t, h, "/flow", `{"id":"ignored"}`, 201); got != `{"id":"flow"}` {
			t.Fatal(got)
		}
		post(t, h, "/create", `{"id":"flow"}`, 409)
	})
	t.Run("ConcurrentCreate", func(t *testing.T) {
		start := make(chan struct{})
		results := make(chan int, 2)
		for i := 0; i < 2; i++ {
			go func() {
				w := httptest.NewRecorder()
				<-start
				h.ServeHTTP(w, httptest.NewRequest("POST", "/create", strings.NewReader(order)))
				results <- w.Code
			}()
		}
		close(start)
		a, b := <-results, <-results
		if !(a == 201 && b == 409 || a == 409 && b == 201) {
			t.Fatal(a, b)
		}
	})
	t.Run("DocumentedCreate", func(t *testing.T) {
		data, err := os.ReadFile("../../docs/examples/dynamodb.yaml")
		if err != nil {
			t.Fatal(err)
		}
		router := completeRouter(t, data)
		const body = `{"id":"doc-order"}`
		if got := post(t, router, "/orders", body, 201); got != body {
			t.Fatal(got)
		}
		post(t, router, "/orders", body, 409)
	})
}
