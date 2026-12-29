package client_http

import (
	"bytes"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestReadBodyHint(t *testing.T) {
	for _, n := range []int{5, 32 << 10, 65536, 65537} {
		data := bytes.Repeat([]byte("x"), n)
		got, err := ReadBody(bytes.NewReader(data), 65536, 0)
		if err != nil || !bytes.Equal(got, data) {
			t.Errorf("size hint changed body at %d", n)
		}
	}
	reader := io.MultiReader(bytes.NewReader(make([]byte, 32<<10)), brokenBody{})
	if _, err := ReadBody(reader, 65536, 0); err != io.ErrUnexpectedEOF {
		t.Fatalf("lost read failure: %v", err)
	}
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

func TestClientPool(t *testing.T) {
	c, err := GetHttpClient(&HttpClientRequestData{})
	if err != nil {
		t.Fatal(err)
	}
	other, err := GetHttpClient(&HttpClientRequestData{Timeout: time.Second})
	if err != nil || other != c {
		t.Fatal("client not reused")
	}
	tr := c.Transport.(*http.Transport)
	if tr.MaxIdleConns != 100 || tr.MaxIdleConnsPerHost != 16 || tr.IdleConnTimeout != 90*time.Second {
		t.Fatal("unexpected idle connection bounds")
	}
}
