package oauth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

// FlowTimeout bounds how long we wait for the user to finish signing in.
var FlowTimeout = 5 * time.Minute

type FlowConfig struct {
	ClientID      string
	ClientSecret  string // optional; sent only for confidential clients
	TokenEndpoint string
	AuthEndpoint  string
	RedirectURI   string
	Scope         string
}

func randomState() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func PerformOAuthFlow(cfg FlowConfig, openBrowser func(string)) (string, string, int, error) {
	if cfg.ClientID == "" || cfg.AuthEndpoint == "" || cfg.TokenEndpoint == "" {
		return "", "", 0, fmt.Errorf("client ID, authorization URL and token URL are required")
	}

	verifier, challenge, err := generatePKCE()
	if err != nil {
		return "", "", 0, err
	}
	state, err := randomState()
	if err != nil {
		return "", "", 0, err
	}

	if cfg.RedirectURI == "" {
		cfg.RedirectURI = "http://127.0.0.1:8090/callback"
	}
	u, err := url.Parse(cfg.RedirectURI)
	if err != nil || u.Host == "" {
		return "", "", 0, fmt.Errorf("invalid redirect URI %q", cfg.RedirectURI)
	}

	_, codeChan, errChan, cleanup, err := StartCallbackServer(u.Host, u.Path, state)
	if err != nil {
		return "", "", 0, fmt.Errorf("could not listen on %s: %w", u.Host, err)
	}
	defer cleanup()

	authUrl := buildUrl(AuthUrlParams{
		authEndpoint:  cfg.AuthEndpoint,
		clientID:      cfg.ClientID,
		redirectURI:   cfg.RedirectURI,
		scope:         cfg.Scope,
		state:         state,
		codeChallenge: challenge,
	}, url.Values{})

	openBrowser(authUrl)

	var code string
	select {
	case code = <-codeChan:
	case err := <-errChan:
		return "", "", 0, err
	case <-time.After(FlowTimeout):
		return "", "", 0, fmt.Errorf("timed out waiting for sign-in after %s", FlowTimeout)
	}

	tokenBody, err := exchangeCodeForToken(ExchangeCodeForTokenParams{
		tokenEndpoint: cfg.TokenEndpoint,
		clientID:      cfg.ClientID,
		clientSecret:  cfg.ClientSecret,
		redirectURI:   cfg.RedirectURI,
		code:          code,
		codeVerifier:  verifier,
	})
	if err != nil {
		return "", "", 0, err
	}

	var tokenRes struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(tokenBody, &tokenRes); err != nil {
		return "", "", 0, fmt.Errorf("failed to parse token response: %w", err)
	}
	if tokenRes.AccessToken == "" {
		return "", "", 0, fmt.Errorf("token response contained no access_token")
	}

	return tokenRes.AccessToken, tokenRes.RefreshToken, tokenRes.ExpiresIn, nil
}
