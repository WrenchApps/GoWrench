//go:build external

package external_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sns"
)

func TestSNS(t *testing.T) {
	t.Setenv("AWS_ENDPOINT_URL_SNS", "http://sns:4566")
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "us-east-1")
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client := sns.NewFromConfig(cfg)
	topic, err := client.CreateTopic(ctx, &sns.CreateTopicInput{Name: aws.String("orders")})
	if err != nil {
		t.Fatal(err)
	}
	type event struct{ Type, Token, Message, TopicArn string }
	events := make(chan event, 4)
	listener, err := net.Listen("tcp", ":8888")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var e event
		if json.NewDecoder(r.Body).Decode(&e) != nil {
			w.WriteHeader(400)
			return
		}
		select {
		case events <- e:
		case <-ctx.Done():
		}
	})}
	go server.Serve(listener)
	defer server.Close()
	next := func() event {
		t.Helper()
		select {
		case e := <-events:
			return e
		case <-ctx.Done():
			t.Fatal("timed out waiting for SNS callback")
			return event{}
		}
	}
	_, err = client.Subscribe(ctx, &sns.SubscribeInput{TopicArn: topic.TopicArn, Protocol: aws.String("http"), Endpoint: aws.String("http://suite:8888/events")})
	if err != nil {
		t.Fatal(err)
	}
	confirmation := next()
	if confirmation.Type != "SubscriptionConfirmation" {
		t.Fatal(confirmation.Type)
	}
	_, err = client.ConfirmSubscription(ctx, &sns.ConfirmSubscriptionInput{Token: &confirmation.Token, TopicArn: topic.TopicArn})
	if err != nil {
		t.Fatal(err)
	}
	h := serviceRouter(t, `api:
  endpoints: [{route: /orders, method: post, actionId: publish}]
actions:
  - id: publish
    type: snsPublish
    sns:
      topicArn: `+*topic.TopicArn)
	const payload = `{"order":"A1"}`
	got := post(t, h, "/orders", payload, 202)
	if got != "{ 'success': 'true' }" {
		t.Errorf("response changed: %s", got)
	}
	e := next()
	if e.Type != "Notification" || e.TopicArn != *topic.TopicArn || e.Message != payload {
		t.Fatalf("unexpected notification: %+v", e)
	}
}
