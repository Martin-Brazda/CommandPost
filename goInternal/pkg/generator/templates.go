package generator

import (
	"text/template"
)

const endpointTemplate = `package cmd

import (
{{- range .Imports}}
	"{{.}}"
{{- end}}
)

func New{{.GoName}}Cmd() *cobra.Command {
{{.VarDecls}}
    cmd := &cobra.Command{
        Use:   "{{.CommandName}}",
        Short: {{printf "%q" .Short}},
        RunE: func(cmd *cobra.Command, args []string) error {
{{.Validation}}
            cfg := config.Load(AppName, Env)
            pathWithParams := {{printf "%q" .Path}}
{{.PathReplacements}}
            // build URL and query params
            u := url.URL{Path: pathWithParams}
            q := url.Values{}
{{.QueryBuild}}
            u.RawQuery = q.Encode()
            fullUrl := strings.TrimRight(cfg.BaseURL, "/") + u.String()

{{.BodyHandling}}

            req, err := http.NewRequest("{{.Method}}", fullUrl, bodyReader)
            if err != nil {
                return err
            }

{{.HeaderHandling}}
{{.HeaderBuild}}
{{.CookieBuild}}
{{.AuthCode}}

			if Debug {
				utils.DebugPrintRequest(req, &bodyReader)
			}

            client := &http.Client{
                Timeout: cfg.Timeout,
            }
            resp, err := client.Do(req)
            if err != nil {
                return err
            }
            
            {{if .ResponseModel}}
            var respObj {{if .IsArray}}[]{{end}}models.{{.ResponseModel}}
            if err := utils.ResponsePrint(resp, &respObj, Output); err != nil {
                return err
            }
            {{else}}
            if err := utils.ResponsePrint(resp, nil, Output); err != nil {
                return err
            }
            {{end}}
            return nil
        },
    }
{{.FlagsSetup}}
    return cmd
}
`

const tagTemplate = `package cmd

import (
	"github.com/spf13/cobra"
)

func New{{.Tag}}Cmd() *cobra.Command {
	return &cobra.Command{
		Use:   "{{.Use}}",
		Short: {{printf "%q" (print "Commands related to " .TagOriginal)}},
	}
}
`

const rootTemplate = `package cmd

import (
	"github.com/spf13/cobra"
)

// AppName names the binary, its config folder (~/.<AppName>) and its env var prefix.
const AppName = {{printf "%q" .AppName}}

var Debug bool
var Env string
var Output string

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   AppName,
		// Runtime failures (HTTP errors, network errors) shouldn't dump the usage text,
		// and main's cobra.CheckErr already prints the error once.
		SilenceUsage:  true,
		SilenceErrors: true,
		Short: AppName + " is a command-line tool to interact with the API",
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: false,
			HiddenDefaultCmd:  false,
		},
	}
	
	cmd.PersistentFlags().BoolVar(&Debug, "debug", false, "Debug mode Show request/response details")
	cmd.PersistentFlags().StringVar(&Env, "env", "", "Environment to use (e.g. production, staging)")
	cmd.PersistentFlags().StringVar(&Output, "output", "pretty", "Output format (pretty, json, table, csv)")

	return cmd
}
`

const utilTemplate = `package utils
import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
)

func GetBodyReader(body string) (io.Reader, error) {
	var bodyReader io.Reader
	if body != "" {
		if strings.HasPrefix(body, "@") {
			fname := strings.TrimPrefix(body, "@")
			var data []byte
			var err error
			if fname == "-" {
				data, err = io.ReadAll(os.Stdin)
				if err != nil {
					return nil, err
				}
			} else {
				data, err = os.ReadFile(fname)
				if err != nil {
					return nil, err
				}
			}
			bodyReader = bytes.NewReader(data)
		} else if body == "-" {
			data, err := io.ReadAll(os.Stdin)
			if err != nil {
				return nil, err
				}
			bodyReader = bytes.NewReader(data)
		} else {
			bodyReader = bytes.NewReader([]byte(body))
		}
	} else {
		return nil, nil
	}
	return bodyReader, nil
}

// writeJSON prints v as indented JSON without HTML-escaping (& stays &).
func writeJSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// ResponsePrint writes the response body to stdout. Non-2xx responses still print their
// body, then return an error so the CLI exits non-zero and scripts can detect failure.
func ResponsePrint(resp *http.Response, target interface{}, format string) error {
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	ok := resp.StatusCode >= 200 && resp.StatusCode < 300
	if !ok {
		fmt.Fprintf(os.Stderr, "Request failed: %s %s -> %s\n", resp.Request.Method, resp.Request.URL, resp.Status)
	}

	if len(bytes.TrimSpace(body)) == 0 {
		// e.g. 204 No Content
	} else if strings.Contains(resp.Header.Get("Content-Type"), "json") {
		if target != nil && ok && json.Unmarshal(body, target) == nil {
			switch format {
			case "table":
				TablePrint(target)
			case "csv":
				CSVPrint(target)
			default:
				if err := writeJSON(target); err != nil {
					return err
				}
			}
		} else {
			var generic interface{}
			if json.Unmarshal(body, &generic) == nil {
				if err := writeJSON(generic); err != nil {
					return err
				}
			} else {
				fmt.Println(string(body))
			}
		}
	} else {
		fmt.Println(string(body))
	}

	if !ok {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}

// DebugPrintRequest prints the outgoing request to stderr. It reads a copy of the body via
// req.GetBody, so the body that is actually sent is left intact.
func DebugPrintRequest(req *http.Request, _ *io.Reader) error {
	w := os.Stderr
	fmt.Fprintln(w, "---DEBUG INFO---")
	fmt.Fprintf(w, "%-15s: %s\n", "Request Method", req.Method)
	fmt.Fprintf(w, "%-15s: %s\n", "URL", req.URL.String())
	for k, v := range req.Header {
		val := strings.Join(v, ", ")
		if strings.EqualFold(k, "Authorization") || strings.Contains(strings.ToLower(k), "key") {
			val = "(redacted)"
		}
		fmt.Fprintf(w, "%-15s: %s: %s\n", "Header", k, val)
	}
	if req.GetBody == nil {
		fmt.Fprintf(w, "%-15s: %s\n", "Request Body", "(empty)")
		fmt.Fprintln(w, "----------------")
		return nil
	}
	rc, err := req.GetBody()
	if err != nil {
		return err
	}
	data, err := io.ReadAll(rc)
	rc.Close()
	if err != nil {
		return err
	}
	var parsed interface{}
	if json.Unmarshal(data, &parsed) == nil {
		pretty, _ := json.MarshalIndent(parsed, "", "  ")
		data = pretty
	}
	fmt.Fprintf(w, "%-15s: %s\n", "Request Body", string(data))
	fmt.Fprintln(w, "----------------")
	return nil
}

func CheckBody(body string, bodyObj map[string]interface{}, bodyReader *io.Reader, required bool) error {
	if body == "" && len(bodyObj) <= 0 {
		if !required {
			return nil
		}
		return fmt.Errorf("a request body is required: use --body or the --body-* flags")
	}
	if body == "" && len(bodyObj) > 0 {
		data, err := json.Marshal(bodyObj)
		if err != nil {
			return err
		}
		*bodyReader = bytes.NewReader(data)
	}
	return nil
}

func TablePrint(target interface{}) {
	v := reflect.ValueOf(target)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Slice {
		fmt.Println("Table output only supported for lists")
		return
	}

	if v.Len() == 0 {
		fmt.Println("No data found")
		return
	}

	t := v.Index(0).Type()
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Print Headers
	var headers []string
	for i := 0; i < t.NumField(); i++ {
		headers = append(headers, t.Field(i).Name)
	}
	fmt.Println(strings.Join(headers, "\t"))

	// Print Rows
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i)
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}
		var row []string
		for j := 0; j < item.NumField(); j++ {
			row = append(row, fmt.Sprintf("%v", item.Field(j).Interface()))
		}
		fmt.Println(strings.Join(row, "\t"))
	}
}

func CSVPrint(target interface{}) {
	v := reflect.ValueOf(target)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Slice {
		fmt.Println("CSV output only supported for lists")
		return
	}

	if v.Len() == 0 {
		return
	}

	t := v.Index(0).Type()
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Print Headers
	var headers []string
	for i := 0; i < t.NumField(); i++ {
		headers = append(headers, t.Field(i).Name)
	}
	fmt.Println(strings.Join(headers, ","))

	// Print Rows
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i)
		if item.Kind() == reflect.Ptr {
			item = item.Elem()
		}
		var row []string
		for j := 0; j < item.NumField(); j++ {
			val := fmt.Sprintf("%v", item.Field(j).Interface())
			if strings.Contains(val, ",") {
				val = "\"" + val + "\""
			}
			row = append(row, val)
		}
		fmt.Println(strings.Join(row, ","))
	}
}
`

var (
	EndpointTmpl = template.Must(template.New("endpoint").Parse(endpointTemplate))
	TagTmpl      = template.Must(template.New("tag").Parse(tagTemplate))
	RootTmpl     = template.Must(template.New("root").Parse(rootTemplate))
	UtilTmpl     = template.Must(template.New("util").Parse(utilTemplate))
)
