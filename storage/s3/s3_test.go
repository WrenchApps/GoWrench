package s3

import (
	"context"
	sdk "github.com/aws/aws-sdk-go-v2/service/s3"
	"os"
	"strings"
	"testing"
	"wrench/storage"
	"wrench/storage/contract"
)

func TestStorage(t *testing.T) {
	endpoint := os.Getenv("GW_TEST_MINIO")
	if endpoint == "" {
		t.Skip("set GW_TEST_MINIO to a disposable server")
	}
	ctx := context.Background()
	s, e := New(ctx, Options{Bucket: "storage-contract", Region: "us-east-1", Endpoint: endpoint, PathStyle: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.client.CreateBucket(ctx, &sdk.CreateBucketInput{Bucket: s.bucket}); e != nil {
		t.Fatal(e)
	}
	contract.Run(t, s)
	const size = 6 << 20
	if e = s.Put(ctx, "large", strings.NewReader(strings.Repeat("x", size)), storage.PutOptions{}); e != nil {
		t.Fatal(e)
	}
	if m, e := s.Stat(ctx, "large"); e != nil || m.Size != size {
		t.Fatal(m, e)
	}
}
