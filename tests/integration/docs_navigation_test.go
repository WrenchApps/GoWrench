package integration_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
)

func readDoc(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(docs, path))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func docFiles(t *testing.T, pattern string) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(docs, pattern))
	if err != nil || len(matches) == 0 {
		t.Fatalf("empty docs pattern %s: %v", pattern, err)
	}
	for i, path := range matches {
		matches[i] = filepath.Base(path)
	}
	return matches
}

func TestDocsNavigation(t *testing.T) {
	if !slices.Equal(docFiles(t, "*.md"), docFiles(t, "pt-br/*.md")) {
		t.Fatal("English and Portuguese page names must match")
	}
	for _, lang := range []string{"", "pt-br/"} {
		t.Run(lang+"pages", func(t *testing.T) {
			checkLanguage(t, lang)
		})
	}
}

func checkDocBlock(t *testing.T, page, block string) {
	t.Helper()
	// A standalone headers fragment belongs under http.request.
	if strings.HasPrefix(block, "headers:") {
		block = "actions:\n  - http:\n      request:\n        " + strings.ReplaceAll(block, "\n", "\n        ")
	}
	var cfg settings.ApplicationSettings
	d := yaml.NewDecoder(strings.NewReader(docFixture(block)))
	d.KnownFields(true)
	if err := d.Decode(&cfg); err != nil {
		t.Errorf("%s: %v", page, err)
		return
	}
	if cfg.Service == nil || cfg.Api == nil || cfg.Connections != nil && cfg.Connections.DynamoDb != nil {
		return
	}
	install(t, &cfg)
	result := cfg.Valid()
	result.Append(cross_validation.Valid())
	if result.HasError() {
		t.Errorf("%s: %v", page, result.GetErrors())
	}
}

func checkLanguage(t *testing.T, lang string) {
	fence := regexp.MustCompile("(?ms)^\x60\x60\x60yaml\n(.*?)^\x60\x60\x60")

	sidebar := readDoc(t, lang+"_sidebar.md")
	shown := map[string]bool{}
	for _, page := range docFiles(t, lang+"*.md") {
		name := lang + page
		content := readDoc(t, name)
		route := strings.TrimSuffix(page, ".md")
		if page == "README.md" {
			route = ""
		}
		if page != "_sidebar.md" && !strings.Contains(sidebar, "](/"+lang+route+")") {
			t.Errorf("missing sidebar entry for %s", name)
		}
		checkLinks(t, name, lang, content)
		for _, block := range fence.FindAllStringSubmatch(content, -1) {
			shown[strings.TrimSpace(block[1])] = true
			checkDocBlock(t, name, block[1])
		}
	}
	for _, file := range docFiles(t, "examples/*.yaml") {
		if !shown[strings.TrimSpace(readDoc(t, "examples/"+file))] {
			t.Errorf("%s is missing or outdated in %s", file, lang)
		}
	}
}

func checkLinks(t *testing.T, name, lang, content string) {
	link := regexp.MustCompile(`\]\(([^)]+)\)|href="#(/[^"]*)"`)

	for _, m := range link.FindAllStringSubmatch(content, -1) {
		target := m[1] + m[2]
		if strings.HasPrefix(target, "https://") || strings.HasPrefix(target, "http://") {
			continue
		}
		target, _, _ = strings.Cut(target, "#")
		if target == "" {
			continue
		}
		if strings.HasPrefix(target, "/") {
			target = target[1:]
		} else {
			target = lang + target
		}
		if target == "" || strings.HasSuffix(target, "/") {
			target += "README.md"
		}
		if filepath.Ext(target) == "" {
			target += ".md"
		}
		if _, err := os.Stat(filepath.Join(docs, target)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}

}
