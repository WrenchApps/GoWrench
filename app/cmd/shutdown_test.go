//go:build linux

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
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
	defer close(release)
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
	err = <-exit
	if err == nil || cmd.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGTERM {
		t.Fatalf("expected SIGTERM, got %v", err)
	}
	if err := <-response; !errors.Is(err, io.EOF) && !errors.Is(err, syscall.ECONNRESET) {
		t.Fatalf("expected dropped connection, got %v", err)
	} else {
		t.Logf("in-flight request interrupted: %v", err)
	}
}
