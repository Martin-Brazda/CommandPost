package db

import (
	pkg "CommandPost/goInternal/pkg/inAppExec"
	"encoding/json"
)

type HistoryRecord struct {
	ID        int    `json:"id"`
	Request   string `json:"request"`
	Response  string `json:"response"`
	Timestamp string `json:"timestamp"`
}

type Collection struct {
	Name     string            `json:"name"`
	Requests []pkg.RequestData `json:"requests"`
}

type PostmanCollection struct {
	Info Info   `json:"info"`
	Item []Item `json:"item"`
}

type Info struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Schema      string `json:"schema"`
}

type Item struct {
	Name     string   `json:"name"`
	Request  *Request `json:"request,omitempty"`
	Response []any    `json:"response"`
	Item     []Item   `json:"item,omitempty"`
}

type Request struct {
	Method      string `json:"method"`
	URL         URL    `json:"url"`
	Header      []KV   `json:"header"`
	Body        *Body  `json:"body"`
	Description string `json:"description"`
}

// URL accepts both Postman forms: a plain string or an object with "raw".
type URL struct {
	Raw string `json:"raw"`
}

func (u *URL) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		u.Raw = s
		return nil
	}
	type plain URL
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*u = URL(p)
	return nil
}

type KV struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled,omitempty"`
}

type Body struct {
	Mode       string   `json:"mode"`
	Raw        string   `json:"raw,omitempty"`
	URLEncoded []FormKV `json:"urlencoded,omitempty"`
	FormData   []FormKV `json:"formdata,omitempty"`
}

type FormKV struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Type     string `json:"type,omitempty"` // "text" or "file"
	Src      any    `json:"src,omitempty"`  // file path (string or list) for file parts
	Disabled bool   `json:"disabled,omitempty"`
}

type Environment struct {
	ID           int               `json:"id"`
	Name         string            `json:"name"`
	BaseURL      string            `json:"base_url"`
	AccessToken  string            `json:"access_token"`
	RefreshToken string            `json:"refresh_token"`
	ExpiresAt    string            `json:"expires_at"`
	AuthURL      string            `json:"auth_url"`
	TokenName    string            `json:"token_name"`
	TokenURL     string            `json:"token_url"`
	ClientID     string            `json:"client_id"`
	ClientSecret string            `json:"client_secret"`
	RedirectURI  string            `json:"redirect_uri"`
	Scope        string            `json:"scope"`
	Variables    map[string]string `json:"variables"`
	CreatedAt    string            `json:"created_at"`
	LastUsed     string            `json:"last_used"`
}

type DbQuery struct {
	Query  string
	Args   []any
	Result chan error
}

type HistoryEntry struct {
	Request  json.RawMessage `json:"request"`
	Response json.RawMessage `json:"response"`
}

type HistoryExport struct {
	History []HistoryEntry `json:"history"`
}
