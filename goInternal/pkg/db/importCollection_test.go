package db

import (
	"encoding/json"
	"testing"

	pkg "CommandPost/goInternal/pkg/inAppExec"
)

const postmanSample = `{
  "info": {"name": "Sample", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
  "item": [
    {"name": "string url", "request": {"method": "GET", "url": "https://api.example.com/users",
      "header": [{"key": "X-On", "value": "1"}, {"key": "X-Off", "value": "0", "disabled": true}]}},
    {"name": "folder", "item": [
      {"name": "object url", "request": {"method": "POST",
        "url": {"raw": "https://api.example.com/login", "host": ["api","example","com"]},
        "body": {"mode": "urlencoded", "urlencoded": [{"key": "user", "value": "ada lovelace"}, {"key": "skip", "value": "x", "disabled": true}]}}},
      {"name": "upload", "request": {"method": "POST", "url": "https://api.example.com/upload",
        "body": {"mode": "formdata", "formdata": [{"key": "note", "value": "hi", "type": "text"}, {"key": "doc", "type": "file", "src": "/tmp/a.pdf"}]}}},
      {"name": "raw", "request": {"url": "https://api.example.com/raw", "body": {"mode": "raw", "raw": "{\"a\":1}"}}}
    ]}
  ]
}`

func TestImportHandlesPostmanVariants(t *testing.T) {
	var col PostmanCollection
	if err := json.Unmarshal([]byte(postmanSample), &col); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	var reqs []pkg.RequestData
	collectRequests(col.Item, &reqs)
	if len(reqs) != 4 {
		t.Fatalf("got %d requests, want 4 (nested folders included)", len(reqs))
	}

	if reqs[0].URL != "https://api.example.com/users" {
		t.Errorf("string url = %q", reqs[0].URL)
	}
	if reqs[0].Headers["X-On"] != "1" {
		t.Errorf("enabled header missing: %v", reqs[0].Headers)
	}
	if _, ok := reqs[0].Headers["X-Off"]; ok {
		t.Errorf("disabled header was imported")
	}

	if reqs[1].URL != "https://api.example.com/login" {
		t.Errorf("object url = %q", reqs[1].URL)
	}
	if reqs[1].Body != "user=ada+lovelace" {
		t.Errorf("urlencoded body = %q", reqs[1].Body)
	}
	if reqs[1].Headers["Content-Type"] != "application/x-www-form-urlencoded" {
		t.Errorf("urlencoded content-type = %q", reqs[1].Headers["Content-Type"])
	}

	if p := reqs[2].FormData["note"]; p.Value != "hi" || p.IsFile {
		t.Errorf("text part = %+v", p)
	}
	if p := reqs[2].FormData["doc"]; p.Value != "/tmp/a.pdf" || !p.IsFile {
		t.Errorf("file part = %+v", p)
	}

	if reqs[3].Method != "GET" || reqs[3].Body != `{"a":1}` {
		t.Errorf("raw request = %+v", reqs[3])
	}
}
