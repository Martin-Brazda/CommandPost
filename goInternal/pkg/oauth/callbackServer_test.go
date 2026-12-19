package oauth

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func startTestServer(t *testing.T, state string) (string, chan string, chan error) {
	t.Helper()
	addr, codes, errs, cleanup, err := StartCallbackServer("127.0.0.1:0", "/cb", state)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	return addr, codes, errs
}

func get(t *testing.T, u string) int {
	t.Helper()
	res, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestCallbackAcceptsMatchingState(t *testing.T) {
	addr, codes, _ := startTestServer(t, "s3cret")
	if code := get(t, addr+"?code=abc&state=s3cret"); code != 200 {
		t.Fatalf("status %d", code)
	}
	select {
	case c := <-codes:
		if c != "abc" {
			t.Errorf("code = %q", c)
		}
	case <-time.After(time.Second):
		t.Fatal("no code delivered")
	}
}

func TestCallbackRejectsWrongState(t *testing.T) {
	addr, codes, errs := startTestServer(t, "expected")
	if code := get(t, addr+"?code=abc&state=forged"); code != 400 {
		t.Fatalf("status %d, want 400", code)
	}
	select {
	case <-codes:
		t.Fatal("a code with a forged state must not be accepted")
	case err := <-errs:
		if !strings.Contains(err.Error(), "state") {
			t.Errorf("err = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("no error delivered")
	}
}

func TestCallbackReportsProviderError(t *testing.T) {
	addr, _, errs := startTestServer(t, "s")
	get(t, addr+"?error=access_denied&error_description=user+said+no")
	select {
	case err := <-errs:
		if !strings.Contains(err.Error(), "access_denied") {
			t.Errorf("err = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("no error delivered")
	}
}

func TestRepeatedCallbackDoesNotBlock(t *testing.T) {
	addr, _, _ := startTestServer(t, "s")
	// Nobody reads the channel; a second hit (e.g. a browser reload) must still return.
	done := make(chan struct{})
	go func() {
		get(t, addr+"?code=1&state=s")
		get(t, addr+"?code=2&state=s")
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("second callback blocked")
	}
}

func TestAuthURLCarriesStateAndPKCE(t *testing.T) {
	raw := buildUrl(AuthUrlParams{
		authEndpoint: "https://idp.example/auth", clientID: "cid", redirectURI: "http://127.0.0.1:8090/callback",
		scope: "openid", state: "st", codeChallenge: "ch",
	}, nil)
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	for k, want := range map[string]string{"state": "st", "code_challenge": "ch", "code_challenge_method": "S256", "client_id": "cid", "response_type": "code"} {
		if q.Get(k) != want {
			t.Errorf("%s = %q, want %q", k, q.Get(k), want)
		}
	}
}

func TestRandomStateIsUnique(t *testing.T) {
	a, _ := randomState()
	b, _ := randomState()
	if a == "" || a == b {
		t.Errorf("states not random: %q %q", a, b)
	}
}
