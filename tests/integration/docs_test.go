package integration_test

import (
	"fmt"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"wrench/app/cross_validation"
	settings "wrench/app/manifest/application_settings"
)

const docs = "../../docs/"

func docFixture(data string) string {
	return strings.ReplaceAll(data, "{{STORAGE_ROOT}}", "/data")
}

func TestDocsExamples(t *testing.T) {
	for _, file := range docFiles(t, "examples/*.yaml") {
		name := strings.TrimSuffix(file, ".yaml")
		t.Run(name, func(t *testing.T) {
			decoder := yaml.NewDecoder(strings.NewReader(readDoc(t, "examples/"+file)))
			decoder.KnownFields(true)
			if err := decoder.Decode(new(settings.ApplicationSettings)); err != nil {
				t.Fatal(err)
			}
			cfg, err := settings.ParseMapToApplicationSetting(map[string][]byte{file: []byte(docFixture(readDoc(t, "examples/"+file)))})
			if err != nil {
				t.Fatal(err)
			}
			install(t, cfg)
			result := cfg.Valid()
			// DynamoDB cross-validation consults the live table registry in TestDynamoDB.
			if name != "dynamodb" {
				result.Append(cross_validation.Valid())
			}
			if result.HasError() {
				t.Fatal(result.GetErrors())
			}
		})
	}
}

func TestDocsRecipes(t *testing.T) {
	for _, tc := range []struct{ name, method, path, input, want string }{
		{"hello", "GET", "/hello", "", `{"message":"Hello, GoWrench!"}`},
		{"flow", "GET", "/hello", "", `{"message":"Hello, GoWrench!"}`},
		{"http-limits", "POST", "/echo", "ping", "ping"},
		{"transform", "POST", "/orders", `{"code":"A1","internal":true}`, `{"id":"A1","reference":"A1"}`},
		{"encode", "POST", "/encode", "42", "aWQtNDI="},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.input))
			if tc.name == "transform" {
				r.Header.Set("Content-Type", "application/json")
			}
			router(t, loadExample(t, tc.name)).ServeHTTP(w, r)
			if w.Code != 200 || w.Body.String() != tc.want {
				t.Fatalf("got %d %q, want 200 %q", w.Code, w.Body.String(), tc.want)
			}
		})
	}
}

func TestDocsFields(t *testing.T) {
	for _, pt := range []bool{false, true} {
		path := docs + "fields.md"
		text := func(en, br string) string {
			if pt {
				return br
			}
			return en
		}
		if pt {
			path = docs + "pt-br/fields.md"
		}
		var b strings.Builder
		fmt.Fprintln(&b, text("# YAML field index", "# Índice de campos YAML"))
		fmt.Fprintln(&b, text("\nPaths start at the manifest root. Each [] selects one list entry. Types describe decoding. See [configuration](configuration.md) for required combinations and defaults.", "\nOs caminhos começam na raiz do manifesto. Cada [] indica um item de lista. Os tipos descrevem a leitura do YAML. Consulte [configuração](configuration.md) para combinações obrigatórias e padrões."))
		writeFields(&b, text, reflect.TypeOf(settings.ApplicationSettings{}), "")
		if os.Getenv("GW_UPDATE_FIELDS") == "1" {
			if err := os.WriteFile(path, []byte(b.String()), 0644); err != nil {
				t.Fatal(err)
			}
		}
		data, err := os.ReadFile(path)
		if err != nil || strings.ReplaceAll(string(data), "\r\n", "\n") != b.String() {
			t.Errorf("regenerate %s with GW_UPDATE_FIELDS=1 go test -count=1 -run TestDocsFields ./tests/integration", path)
		}
	}
}

type translation func(string, string) string

func writeFields(b *strings.Builder, text translation, typ reflect.Type, prefix string) {
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Tag.Get("yaml") == ",inline" && f.Type.Kind() == reflect.Struct {
			writeFields(b, text, f.Type, prefix)
			continue
		}
		key := strings.Split(f.Tag.Get("yaml"), ",")[0]
		if key == "" || key == "-" {
			continue
		}
		if prefix == "" {
			fmt.Fprintf(b, "\n## %s\n\n%s | %s\n---|---\n", key, text("Path", "Caminho"), text("Type", "Tipo"))
		}
		name := prefix + key
		v, list := fieldType(f.Type)
		label := fieldLabel(text, key, v)
		if list {
			label = text("list of ", "lista de ") + label
			name += "[]"
		}
		fmt.Fprintf(b, "%c%s%c | %s\n", 96, name, 96, label)
		if v.Kind() == reflect.Struct {
			writeFields(b, text, v, name+".")
		}
	}
}

func fieldType(v reflect.Type) (reflect.Type, bool) {
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	list := v.Kind() == reflect.Slice
	if list {
		v = v.Elem()
		if v.Kind() == reflect.Pointer {
			v = v.Elem()
		}
	}

	return v, list
}

func fieldLabel(text translation, key string, v reflect.Type) string {
	label := v.Kind().String()
	switch v.Kind() {
	case reflect.Struct:
		label = text("object", "objeto")
	case reflect.Map:
		label = text("map", "mapa")
	case reflect.Interface:
		label = text("dynamic", "dinâmico")
	case reflect.String:
		label = text("string", "texto")
	case reflect.Int, reflect.Int32, reflect.Int64:
		label = text("integer", "inteiro")
	}
	if v.PkgPath() == "time" && v.Name() == "Duration" {
		label = text("duration", "duração")
	}
	if key == "maxRequestBodySize" || key == "maxResponseBodySize" {
		label = text("size", "tamanho")
	}

	return label
}

func TestDocsExpressions(t *testing.T) {
	h := router(t, loadExample(t, "expressions"))
	for _, tc := range []struct {
		input, channel, want string
	}{
		{`{"user":{"name":"","points":0,"active":false}}`, "app", `{"active":false,"channel":"app","display":"guest","points":0,"raw":""}`},
		{`{"user":{}}`, "", `{"active":"unknown","channel":"web","display":"guest","points":"unknown","raw":"guest"}`},
		{`{"user":{"name":null}}`, "", `{"active":"unknown","channel":"web","display":"guest","points":"unknown","raw":"guest"}`},
	} {
		r := httptest.NewRequest("POST", "/profile", strings.NewReader(tc.input))
		r.Header.Set("Content-Type", "application/json")
		if tc.channel != "" {
			r.Header.Set("X-Channel", tc.channel)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || w.Body.String() != tc.want {
			t.Errorf("%s got %d %s, want 200 %s", tc.input, w.Code, w.Body, tc.want)
		}
	}
}

func TestDocsExampleCatalog(t *testing.T) {
	for _, lang := range []string{"", "pt-br/"} {
		page := lang + "examples.md"
		links := readDoc(t, page)
		for _, file := range docFiles(t, "examples/*.yaml") {
			if !strings.Contains(links, "](https://wrenchapps.github.io/GoWrench/examples/"+file+")") {
				t.Errorf("%s is missing %s", page, file)
			}
		}
	}
}
