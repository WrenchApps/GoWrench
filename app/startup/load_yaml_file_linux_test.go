package startup

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestManifestDescriptorLimit(t *testing.T) {
	// Limit only a subprocess so other tests keep their normal descriptor budget.
	if os.Getenv("GW_TEST_LOW_NOFILE") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestManifestDescriptorLimit$")
		cmd.Env = append(os.Environ(), "GW_TEST_LOW_NOFILE=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return
	}
	path := filepath.Join(t.TempDir(), "app.yaml")
	const data = "service: {name: fixture}"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
		t.Fatal(err)
	}
	limit.Cur = min(limit.Max, 64)
	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &limit); err != nil {
		t.Fatal(err)
	}
	files, err := LoadYamlFile(strings.Repeat(path+",", 100) + path)
	if err != nil || string(files[path]) != data {
		t.Fatalf("load: %v", err)
	}
	if files, err := LoadYamlFile(path + "," + path + ".missing"); err == nil || files != nil {
		t.Fatal("missing file must fail the load")
	}
}
