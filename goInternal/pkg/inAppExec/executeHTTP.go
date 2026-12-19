package pkg

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DefaultTimeoutMs applies when a request doesn't set its own timeout.
const DefaultTimeoutMs = 30000

func errorResponse(msg string) ResponseData {
	return ResponseData{
		StatusCode: 0,
		Body:       msg,
		Headers:    map[string]string{"Content-Type": "text/plain"},
	}
}

// buildMultipart encodes form fields; parts marked IsFile carry a local path to upload.
func buildMultipart(parts map[string]FormDataPart) (*bytes.Buffer, string, error) {
	buf := &bytes.Buffer{}
	w := multipart.NewWriter(buf)

	// Stable field order makes requests reproducible (and testable).
	keys := make([]string, 0, len(parts))
	for k := range parts {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		part := parts[k]
		if part.IsFile {
			f, err := os.Open(part.Value)
			if err != nil {
				return nil, "", fmt.Errorf("form field %q: %w", k, err)
			}
			fw, err := w.CreateFormFile(k, filepath.Base(part.Value))
			if err == nil {
				_, err = io.Copy(fw, f)
			}
			f.Close()
			if err != nil {
				return nil, "", fmt.Errorf("form field %q: %w", k, err)
			}
			continue
		}
		if err := w.WriteField(k, part.Value); err != nil {
			return nil, "", fmt.Errorf("form field %q: %w", k, err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf, w.FormDataContentType(), nil
}

func ExecuteHTTP(reqDat RequestData) (ResponseData, error) {
	method := strings.ToUpper(strings.TrimSpace(reqDat.Method))
	if method == "" {
		method = http.MethodGet
	}

	if !strings.HasPrefix(reqDat.URL, "http://") && !strings.HasPrefix(reqDat.URL, "https://") {
		reqDat.URL = "http://" + reqDat.URL
	}

	var bodyReader io.Reader
	multipartType := ""
	// GET and HEAD never carry a body.
	if method != http.MethodGet && method != http.MethodHead {
		if reqDat.Body != "" {
			bodyReader = strings.NewReader(reqDat.Body)
		} else if len(reqDat.FormData) > 0 {
			buf, contentType, err := buildMultipart(reqDat.FormData)
			if err != nil {
				return errorResponse("Error building form data: " + err.Error()), nil
			}
			bodyReader = buf
			multipartType = contentType
		}
	}

	req, err := http.NewRequest(method, reqDat.URL, bodyReader)
	if err != nil {
		return errorResponse("Error creating request: " + err.Error()), nil
	}

	for k, v := range reqDat.Headers {
		req.Header.Set(k, v)
	}
	if multipartType != "" {
		// The boundary is only known here, so it must replace any Content-Type the UI set.
		req.Header.Set("Content-Type", multipartType)
	}

	timeout := reqDat.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeoutMs
	}
	client := &http.Client{Timeout: time.Duration(timeout) * time.Millisecond}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return errorResponse("Error executing request: " + err.Error()), nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ResponseData{}, err
	}
	duration := time.Since(start)

	resHeaders := make(map[string]string)
	for name, header := range resp.Header {
		if len(header) == 0 || name == "" {
			continue
		}
		resHeaders[name] = strings.Join(header, ", ")
	}

	return ResponseData{
		StatusCode: resp.StatusCode,
		Headers:    resHeaders,
		Body:       string(body),
		TimeMs:     duration.Milliseconds(),
		Size:       len(body),
	}, nil
}
