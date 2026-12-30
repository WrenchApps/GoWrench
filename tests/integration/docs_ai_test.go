package integration_test

import (
	"regexp"
	"strings"
	"testing"
)

func indexedDocLinks(t *testing.T, index, base string) map[string]bool {
	t.Helper()
	links := regexp.MustCompile(`\]\(([^)]+)\)`)
	listed := make(map[string]bool)
	for _, match := range links.FindAllStringSubmatch(index, -1) {
		path, ok := strings.CutPrefix(match[1], base)
		if !ok || strings.ContainsAny(path, "#?") || strings.Contains(path, "..") {
			t.Fatalf("expected a direct GoWrench documentation URL, got %q", match[1])
		}
		readDoc(t, path)
		listed[path] = true
	}
	return listed
}

func TestDocsAIIndex(t *testing.T) {
	const base = "https://wrenchapps.github.io/GoWrench/"
	index := readDoc(t, "llms.txt")
	listed := indexedDocLinks(t, index, base)
	for _, file := range docFiles(t, "examples/*.yaml") {
		if !listed["examples/"+file] {
			t.Errorf("add %s to llms.txt", file)
		}
	}
	for _, lang := range []string{"", "pt-br/"} {
		for _, file := range docFiles(t, lang+"*.md") {
			if file != "README.md" && file != "_sidebar.md" && !listed[lang+file] {
				t.Errorf("missing guide %s%s", lang, file)
			}
		}
		if !strings.Contains(readDoc(t, lang+"ai.md"), base+"llms.txt") {
			t.Errorf("missing AI link in %sai.md", lang)
		}
	}
	hello := strings.TrimSpace(readDoc(t, "examples/hello.yaml"))
	if !strings.Contains(index, "```yaml\n"+hello+"\n```") {
		t.Error("llms.txt must include the tested hello.yaml")
	}
}
