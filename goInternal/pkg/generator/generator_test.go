package generator

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// generate runs the generator on testdata/spec.yaml and returns every output file by relative path.
func generate(t *testing.T) map[string]string {
	t.Helper()
	out := t.TempDir()
	if err := NewGenerator().Generate("testdata/spec.yaml", out, "example.com/acme/pet-cli"); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	files := map[string]string{}
	filepath.Walk(out, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		b, _ := os.ReadFile(p)
		rel, _ := filepath.Rel(out, p)
		files[rel] = string(b)
		return nil
	})
	return files
}

func TestGeneratedCodeParses(t *testing.T) {
	files := generate(t)
	fset := token.NewFileSet()
	for name, src := range files {
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		if _, err := parser.ParseFile(fset, name, src, parser.AllErrors); err != nil {
			t.Errorf("%s does not parse: %v", name, err)
		}
	}
}

func TestGenerationIsDeterministic(t *testing.T) {
	a, b := generate(t), generate(t)
	if len(a) != len(b) {
		t.Fatalf("file count differs: %d vs %d", len(a), len(b))
	}
	for name, src := range a {
		if b[name] != src {
			t.Errorf("%s differs between runs", name)
		}
	}
}

func TestGeneratedCommands(t *testing.T) {
	files := generate(t)
	cmd := func(name string) string {
		src, ok := files[filepath.Join("cmd", name)]
		if !ok {
			t.Fatalf("missing cmd/%s", name)
		}
		return src
	}

	if !strings.Contains(cmd("patchpetspetid.go"), `"PATCH"`) {
		t.Error("PATCH operation was not generated")
	}
	if !strings.Contains(cmd("getpets.go"), `req.Header.Set("X-Request-Id"`) {
		t.Error("header parameter is declared but never sent")
	}
	if !strings.Contains(cmd("getpets.go"), `Short: "List \"all\" pets \\ fast"`) {
		t.Error("summary with quotes/backslashes is not escaped")
	}
	if !strings.Contains(cmd("root.go"), `const AppName = "pet-cli"`) {
		t.Error("app name should be the module's last path element")
	}
	if !strings.Contains(files["main.go"], "tag2FA") {
		t.Error("tag starting with a digit should get a valid identifier")
	}
	if strings.Contains(cmd("patchpetspetid.go"), "--body-name is required") {
		t.Error("optional PATCH body must not enforce required fields")
	}
	if !strings.Contains(cmd("postpets.go"), "--body-name is required") {
		t.Error("required POST body should enforce required fields")
	}
}

func TestResolveServerURL(t *testing.T) {
	cases := []struct{ server, spec, want string }{
		{"https://api.example.com/v1/", "spec.yaml", "https://api.example.com/v1"},
		{"/api/v3", "https://petstore3.swagger.io/api/v3/openapi.json", "https://petstore3.swagger.io/api/v3"},
		{"/api/v3", "./local/spec.yaml", ""},
	}
	for _, c := range cases {
		if got := resolveServerURL(c.server, c.spec); got != c.want {
			t.Errorf("resolveServerURL(%q, %q) = %q, want %q", c.server, c.spec, got, c.want)
		}
	}
}

func TestAuthFieldName(t *testing.T) {
	for in, want := range map[string]string{"bearerAuth": "BearerAuthAuth", "api-key": "ApiKeyAuth", "2fa": "Scheme2faAuth"} {
		if got, _ := authFieldName(in); got != want {
			t.Errorf("authFieldName(%q) = %q, want %q", in, got, want)
		}
	}
}
