//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestShutdownInFlight(t *testing.T) {
	if os.Getenv("GW_SHUTDOWN_CHILD") == "1" {
		main()
		return
	}
	started, release := make(chan struct{}), make(chan struct{})
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(started); <-release; w.WriteHeader(201) }))
	defer dest.Close()
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	dir := t.TempDir()
	file := filepath.Join(dir, "service.yaml")
	err := os.WriteFile(file, []byte(fmt.Sprintf(`service: {name: drain, version: "1"}
api:
  endpoints: [{route: /work, method: get, actionId: send}]
actions:
  - id: send
    type: httpRequest
    http:
      request: {method: get, url: "%s"}`, dest.URL)), 0600)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := fmt.Sprint(ln.Addr().(*net.TCPAddr).Port)
	ln.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestShutdownInFlight$")
	cmd.Dir = dir
	cmd.Env = []string{"GW_SHUTDOWN_CHILD=1", "PORT=" + port, "PATH_FILE_CONFIG=" + file}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exit := make(chan error, 1)
	go func() { exit <- cmd.Wait() }()
	base := "http://127.0.0.1:" + port
	client := http.Client{Timeout: 5 * time.Second}
	for {
		res, err := client.Get(base + "/hc")
		if err == nil {
			res.Body.Close()
			break
		}
		select {
		case err := <-exit:
			t.Fatalf("startup failed %v", err)
		case <-time.After(25 * time.Millisecond):
		}
	}
	response := make(chan error, 1)
	go func() {
		res, err := client.Get(base + "/work")
		if res != nil {
			res.Body.Close()
			if res.StatusCode != 201 {
				err = fmt.Errorf("unexpected status %d", res.StatusCode)
			}
		}
		response <- err
	}()
	select {
	case <-started:
	case err := <-response:
		t.Fatalf("unexpected early response %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	for {
		conn, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 100*time.Millisecond)
		if errors.Is(err, syscall.ECONNREFUSED) {
			break
		}
		// A dial racing listener shutdown can be reset. Probe again until refused.
		if err == nil {
			conn.Close()
		} else if !errors.Is(err, syscall.ECONNRESET) {
			t.Fatal(err)
		}
		if ctx.Err() != nil {
			t.Fatal(ctx.Err())
		}
		time.Sleep(10 * time.Millisecond)
	}
	close(release)
	if err := <-response; err != nil {
		t.Fatal(err)
	}
	if err := <-exit; err != nil {
		t.Fatal(err)
	}
}

func TestShutdownDeadline(t *testing.T) {
	for _, v := range []string{"-1", "0", "bad"} {
		if _, err := shutdownTimeout(v); err == nil {
			t.Fatal(v)
		}
	}
	for value, want := range map[string]time.Duration{"": 30 * time.Second, "2": 2 * time.Second} {
		if d, err := shutdownTimeout(value); err != nil || d != want {
			t.Fatal(value, d, err)
		}
	}
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	client := server.Client()
	client.Timeout = 3 * time.Second
	result := make(chan error, 1)
	go func() {
		r, err := client.Get(server.URL)
		if r != nil {
			r.Body.Close()
		}
		result <- err
	}()
	select {
	case <-started:
	case err := <-result:
		t.Fatalf("request never started: %v", err)
	}
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelShutdown()
	if err := drainHTTP(shutdown, server.Config); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if err := <-result; err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected forced close, got %v", err)
	}
}
