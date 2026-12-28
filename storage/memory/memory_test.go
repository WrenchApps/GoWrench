package memory

import (
	"context"
	"testing"
	"wrench/storage/contract"
)

func TestStorage(t *testing.T) {
	contract.Run(t, New())
	if ok, e := New().Exists(context.Background(), "other"); ok || e != nil {
		t.Fatal(ok, e)
	}
}
