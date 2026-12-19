package generator

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
)

// appName derives a short binary name from a module path: "github.com/acme/pet-cli" -> "pet-cli".
func appName(moduleName string) string {
	name := toCLIName(path.Base(moduleName))
	if name == "" {
		return "cli"
	}
	return name
}

func writeRootCmd(outputDir string, moduleName string) error {
	var buf bytes.Buffer
	data := struct {
		ModuleName string
		AppName    string
	}{
		ModuleName: moduleName,
		AppName:    appName(moduleName),
	}

	if err := RootTmpl.Execute(&buf, data); err != nil {
		return err
	}
	path := filepath.Join(outputDir, "cmd", "root.go")
	return os.WriteFile(path, buf.Bytes(), 0644)
}
