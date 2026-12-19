package generator

import (
	"fmt"
	"net/url"
	"sort"

	"github.com/getkin/kin-openapi/openapi3"
)

type Generator struct{}

type CommandInfo struct {
	GoName  string
	CLIName string
}

func NewGenerator() *Generator {
	return &Generator{}
}

func IsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme != "" && u.Host != ""
}

func (g *Generator) Generate(specPath, outputDir string, moduleName string) error {
	loader := openapi3.NewLoader()

	var doc *openapi3.T
	var err error

	if IsURL(specPath) {
		parsedURL, err := url.Parse(specPath)
		if err != nil {
			return fmt.Errorf("invalid URL: %w", err)
		}
		doc, err = loader.LoadFromURI(parsedURL)
	} else {
		doc, err = loader.LoadFromFile(specPath)
	}

	if err != nil {
		return fmt.Errorf("failed to load spec: %w", err)
	}

	if err := createFolders(outputDir); err != nil {
		return err
	}

	schemes := DetectAuth(doc)

	if err := writeGoMod(outputDir, moduleName); err != nil {
		return err
	}

	if err := writeConfig(outputDir, schemes, doc.Servers, specPath); err != nil {
		return err
	}
	if err := writeRootCmd(outputDir, moduleName); err != nil {
		return err
	}

	if err := writeModels(outputDir, doc); err != nil {
		return err
	}

	tagToCmds := make(map[string][]CommandInfo)
	// Sorted paths and a fixed method order keep generated output identical between runs.
	paths := doc.Paths.InMatchingOrder()
	sort.Strings(paths)
	for _, path := range paths {
		pathItem := doc.Paths.Value(path)
		if pathItem == nil {
			continue
		}
		ops := []struct {
			method string
			op     *openapi3.Operation
		}{
			{"get", pathItem.Get}, {"post", pathItem.Post}, {"put", pathItem.Put}, {"patch", pathItem.Patch},
			{"delete", pathItem.Delete}, {"head", pathItem.Head}, {"options", pathItem.Options},
		}

		for _, o := range ops {
			method, op := o.method, o.op
			if op == nil {
				continue
			}

			tag := "Misc"
			if len(op.Tags) > 0 {
				tag = op.Tags[0]
			}

			goName := sanitizeCommandName(path, method)
			cliName := sanitizeCLIName(path, method)
			if err := writeEndpointCmd(outputDir, moduleName, goName, cliName, op, path, method, schemes, &doc.Security); err != nil {
				return err
			}

			tagToCmds[tag] = append(tagToCmds[tag], CommandInfo{GoName: goName, CLIName: cliName})
		}
	}

	for tag := range tagToCmds {
		if err := writeTagCmd(outputDir, tag); err != nil {
			return err
		}
	}

	if err := writeMain(outputDir, moduleName, tagToCmds); err != nil {
		return err
	}

	fmt.Printf("Generated CLI in %s\n", outputDir)
	return nil
}
