package db

import (
	pkg "CommandPost/goInternal/pkg/inAppExec"
	"encoding/json"
	"log"
	"net/url"
	"os"
)

func ImportCollections(dbChan chan<- DbQuery, path string) (*PostmanCollection, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var collection PostmanCollection
	if err := json.Unmarshal(file, &collection); err != nil {
		log.Println("Error unmarshaling Postman collection:", err)
		return nil, err
	}
	if err := SaveImportedCollections(dbChan, &collection); err != nil {
		return nil, err
	}
	return &collection, nil
}

func SaveImportedCollections(dbChan chan<- DbQuery, collection *PostmanCollection) error {
	var allRequests []pkg.RequestData
	collectRequests(collection.Item, &allRequests)

	if len(allRequests) == 0 {
		return nil
	}

	data, err := json.Marshal(allRequests)
	if err != nil {
		return err
	}

	result := make(chan error, 1)
	dbChan <- DbQuery{
		Query:  "INSERT OR REPLACE INTO collections (name, requests) VALUES (?, ?)",
		Args:   []any{collection.Info.Name, string(data)},
		Result: result,
	}

	return <-result
}

func collectRequests(items []Item, allRequests *[]pkg.RequestData) {
	for _, item := range items {
		if item.Request != nil {
			*allRequests = append(*allRequests, toRequestData(item.Request))
		}

		if len(item.Item) > 0 {
			collectRequests(item.Item, allRequests)
		}
	}
}

func toRequestData(r *Request) pkg.RequestData {
	method := r.Method
	if method == "" {
		method = "GET"
	}
	req := pkg.RequestData{
		Method:  method,
		URL:     r.URL.Raw,
		Headers: headersToMap(r.Header),
		Timeout: pkg.DefaultTimeoutMs,
	}
	if r.Body == nil {
		return req
	}
	switch r.Body.Mode {
	case "urlencoded":
		form := url.Values{}
		for _, kv := range r.Body.URLEncoded {
			if !kv.Disabled {
				form.Add(kv.Key, kv.Value)
			}
		}
		req.Body = form.Encode()
		if _, ok := req.Headers["Content-Type"]; !ok {
			req.Headers["Content-Type"] = "application/x-www-form-urlencoded"
		}
	case "formdata":
		req.FormData = map[string]pkg.FormDataPart{}
		for _, kv := range r.Body.FormData {
			if kv.Disabled {
				continue
			}
			if kv.Type == "file" {
				src := ""
				switch v := kv.Src.(type) {
				case string:
					src = v
				case []any:
					if len(v) > 0 {
						src, _ = v[0].(string)
					}
				}
				req.FormData[kv.Key] = pkg.FormDataPart{Value: src, IsFile: true}
			} else {
				req.FormData[kv.Key] = pkg.FormDataPart{Value: kv.Value}
			}
		}
	default:
		req.Body = r.Body.Raw
	}
	return req
}

func headersToMap(headers []KV) map[string]string {
	headerMap := make(map[string]string)
	for _, header := range headers {
		if !header.Disabled {
			headerMap[header.Key] = header.Value
		}
	}
	return headerMap
}
