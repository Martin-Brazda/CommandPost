package generator

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// resolveServerURL turns a spec "servers" entry into an absolute base URL.
// Relative entries (e.g. "/api/v3") are resolved against the spec's own URL; for a spec
// loaded from disk there is nothing to resolve against, so they yield "".
func resolveServerURL(serverURL, specPath string) string {
	if strings.HasPrefix(serverURL, "http://") || strings.HasPrefix(serverURL, "https://") {
		return strings.TrimRight(serverURL, "/")
	}
	if !IsURL(specPath) {
		return ""
	}
	base, err := url.Parse(specPath)
	if err != nil {
		return ""
	}
	ref, err := url.Parse(serverURL)
	if err != nil {
		return ""
	}
	return strings.TrimRight(base.ResolveReference(ref).String(), "/")
}

// authFieldName is the Go field and config key for a security scheme.
func authFieldName(scheme string) (field, key string) {
	field = toGoName(scheme)
	if field == "" || (field[0] >= '0' && field[0] <= '9') {
		field = "Scheme" + field
	}
	return field + "Auth", strings.ToLower(toCLIName(scheme) + "_auth")
}

func writeConfig(outputDir string, schemes map[string]AuthScheme, servers openapi3.Servers, specPath string) error {
	var structFields strings.Builder
	var viperDefaults strings.Builder
	var structAssigns strings.Builder

	for _, name := range sortedSchemeNames(schemes) {
		fieldName, envName := authFieldName(schemes[name].Name)
		envName = strings.ReplaceAll(envName, "-", "_")
		structFields.WriteString(fmt.Sprintf("\t%s string\n", fieldName))
		viperDefaults.WriteString(fmt.Sprintf("\tv.SetDefault(%q, \"\")\n", envName))
		structAssigns.WriteString(fmt.Sprintf("\t\t%s: v.GetString(%q),\n", fieldName, envName))
	}

	defaultBaseURL := ""
	serverMapEntries := []string{}
	seen := map[string]bool{}
	for i, s := range servers {
		resolved := resolveServerURL(s.URL, specPath)
		if i == 0 {
			defaultBaseURL = resolved
		}
		if resolved == "" {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(s.Description))
		if name == "" {
			name = resolved
		}
		name = strings.ReplaceAll(name, " ", "-")
		if seen[name] {
			continue
		}
		seen[name] = true
		serverMapEntries = append(serverMapEntries, fmt.Sprintf("%q: %q", name, resolved))
	}
	// Always declared, so the generated code compiles even when the spec lists no servers.
	serverMapCode := fmt.Sprintf("serverMap := map[string]string{%s}", strings.Join(serverMapEntries, ", "))

	configCode := fmt.Sprintf(`
package config

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	BaseURL string
	Output string
	Timeout time.Duration
%s
}

func Load(appName string, env string) *Config {
	_ = godotenv.Load()
	v := viper.New()

	%s
	v.SetDefault("base_url", %q)
	v.SetDefault("output", "json")
	v.SetDefault("timeout", "30s")
%s

	v.SetConfigName("config")
	v.SetConfigType("yaml")

	homeDir, _ := os.UserHomeDir()
	if homeDir != "" {
		v.AddConfigPath(filepath.Join(homeDir, "." + appName))
	}
	v.AddConfigPath(".")

	v.SetEnvPrefix(strings.ToUpper(appName))
	v.AutomaticEnv()

	_ = v.ReadInConfig()

	baseUrl := v.GetString("base_url")
	if env != "" {
		if url, ok := serverMap[strings.ToLower(env)]; ok {
			baseUrl = url
		}
	}

	timeout, _ := time.ParseDuration(v.GetString("timeout"))
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &Config{
		BaseURL: baseUrl,
		Output: v.GetString("output"),
		Timeout: timeout,
%s
	}
}
`, structFields.String(), serverMapCode, defaultBaseURL, viperDefaults.String(), structAssigns.String())

	path := filepath.Join(outputDir, "config", "config.go")
	return os.WriteFile(path, []byte(configCode), 0644)
}

func sortedSchemeNames(schemes map[string]AuthScheme) []string {
	names := make([]string, 0, len(schemes))
	for n := range schemes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
