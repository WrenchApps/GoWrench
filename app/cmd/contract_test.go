package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestContractStartup(t *testing.T) {
	if os.Getenv("GW_CONTRACT_CHILD") == "1" {
		main()
		return
	}
	for _, tc := range []struct{ name, body, want string }{
		{"repeated", `[{id: demo, rename: ["old:id"], remove: [private], sequence: [rename, rename]}]`, "contract.maps[demo].sequence"},
		{"missing duplicate", `[{id: demo, remove: [private], sequence: [duplicate]}]`, "contract.maps[demo].sequence"},
		{"invalid parse", `[{id: demo, parse: {whenEquals: ["{{flag.yes}}"]}}]`, "parse.whenEquals"},
		{"empty step", `[{id: demo, operations: [{op: trim}]}]`, "operations[0]"},
		{"null map", "[null]", "contract.maps"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			file := filepath.Join(dir, "app.yaml")
			if err := os.WriteFile(file, []byte("service: {name: demo, version: \"1\"}\ncontract:\n  maps: "+tc.body+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestContractStartup$")
			cmd.Dir = dir
			cmd.Env = []string{"GW_CONTRACT_CHILD=1", "PATH_FILE_CONFIG=" + file, "PORT=0"}
			out, err := cmd.CombinedOutput()
			if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || !strings.Contains(string(out), tc.want) {
				t.Fatalf("expected startup rejection for %s: %v %s", tc.want, err, out)
			}
		})
	}
}
