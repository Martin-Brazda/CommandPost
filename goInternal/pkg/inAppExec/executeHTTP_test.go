package pkg

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMultipartSendsValuesAndFiles(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(filePath, []byte("file contents"), 0o644); err != nil {
		t.Fatal(err)
	}

	var gotName, gotFile, gotFilename string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("server could not parse multipart body: %v", err)
			return
		}
		gotName = r.FormValue("name")
		f, hdr, err := r.FormFile("upload")
		if err != nil {
			t.Errorf("missing file part: %v", err)
			return
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		gotFile, gotFilename = string(b), hdr.Filename
	}))
	defer srv.Close()

	res, err := ExecuteHTTP(RequestData{
		Method: "POST",
		URL:    srv.URL,
		// The UI sends this without a boundary; the backend must replace it.
		Headers: map[string]string{"Content-Type": "multipart/form-data"},
		FormData: map[string]FormDataPart{
			"name":   {Value: "Ada"},
			"upload": {Value: filePath, IsFile: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("status %d, body %q", res.StatusCode, res.Body)
	}
	if gotName != "Ada" {
		t.Errorf("text field = %q, want Ada", gotName)
	}
	if gotFile != "file contents" || gotFilename != "hello.txt" {
		t.Errorf("file = %q (%q), want contents of hello.txt", gotFile, gotFilename)
	}
}

func TestMultipartMissingFileIsReported(t *testing.T) {
	res, err := ExecuteHTTP(RequestData{
		Method:   "POST",
		URL:      "http://127.0.0.1:1",
		FormData: map[string]FormDataPart{"f": {Value: "/does/not/exist", IsFile: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 0 || !strings.Contains(res.Body, "form field \"f\"") {
		t.Errorf("want a form-data error, got %d %q", res.StatusCode, res.Body)
	}
}

func TestGetSendsNoBody(t *testing.T) {
	var gotLen int64 = -1
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotLen, gotBody = r.ContentLength, string(b)
	}))
	defer srv.Close()

	_, err := ExecuteHTTP(RequestData{Method: "get", URL: srv.URL, Body: `{"should":"not be sent"}`})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody != "" || gotLen > 0 {
		t.Errorf("GET sent a body: len=%d body=%q", gotLen, gotBody)
	}
}

func TestRawBodyAndHeaders(t *testing.T) {
	var gotBody, gotCT string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody, gotCT = string(b), r.Header.Get("Content-Type")
		w.Header().Add("X-Multi", "a")
		w.Header().Add("X-Multi", "b")
		w.WriteHeader(201)
		io.WriteString(w, "ok")
	}))
	defer srv.Close()

	res, err := ExecuteHTTP(RequestData{
		Method:  "POST",
		URL:     srv.URL,
		Headers: map[string]string{"Content-Type": "application/x-www-form-urlencoded"},
		Body:    "a=1&b=2",
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotBody != "a=1&b=2" || gotCT != "application/x-www-form-urlencoded" {
		t.Errorf("server got body %q content-type %q", gotBody, gotCT)
	}
	if res.StatusCode != 201 || res.Body != "ok" || res.Size != 2 {
		t.Errorf("unexpected response %+v", res)
	}
	if res.Headers["X-Multi"] != "a, b" {
		t.Errorf("multi-value header = %q", res.Headers["X-Multi"])
	}
}

func TestSchemeIsAddedWhenMissing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()

	res, err := ExecuteHTTP(RequestData{Method: "GET", URL: strings.TrimPrefix(srv.URL, "http://")})
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Errorf("status %d, body %q", res.StatusCode, res.Body)
	}
}

func TestTimeoutIsMilliseconds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()

	res, err := ExecuteHTTP(RequestData{Method: "GET", URL: srv.URL, Timeout: 50})
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 0 || !strings.Contains(res.Body, "Error executing request") {
		t.Errorf("expected a timeout error, got %d %q", res.StatusCode, res.Body)
	}
}
