package oauth

import (
	"context"
	"fmt"
	"html"
	"net"
	"net/http"
	"time"
)

const callbackPage = `<html><body style="font-family:sans-serif;padding:40px"><h1>%s</h1><p>%s</p></body></html>`

// StartCallbackServer listens for the OAuth redirect. It accepts a code only when the
// returned state matches expectedState, which blocks forged (CSRF) redirects.
func StartCallbackServer(listenAddr, callbackPath, expectedState string) (string, chan string, chan error, func(), error) {
	// Buffered so a handler never blocks if the flow already finished or a tab reloads.
	codeChan := make(chan string, 1)
	errChan := make(chan error, 1)

	if callbackPath == "" {
		callbackPath = "/callback"
	}

	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if oauthErr := q.Get("error"); oauthErr != "" {
			desc := q.Get("error_description")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, callbackPage, "Authorization failed", html.EscapeString(oauthErr+" "+desc))
			trySend(errChan, fmt.Errorf("authorization denied: %s %s", oauthErr, desc))
			return
		}
		if q.Get("state") != expectedState {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, callbackPage, "Authorization failed", "State mismatch. Start the sign-in again from CommandPost.")
			trySend(errChan, fmt.Errorf("oauth state mismatch"))
			return
		}
		code := q.Get("code")
		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, callbackPage, "Authorization failed", "No authorization code was returned.")
			trySend(errChan, fmt.Errorf("no authorization code received"))
			return
		}
		fmt.Fprintf(w, callbackPage, "Authorization complete", "You can close this window and return to CommandPost.")
		trySend(codeChan, code)
	})

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return "", nil, nil, nil, err
	}

	addr := fmt.Sprintf("http://%s%s", ln.Addr().String(), callbackPath)

	server := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
			trySend(errChan, err)
		}
	}()

	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		server.Shutdown(ctx)
	}

	return addr, codeChan, errChan, cleanup, nil
}

func trySend[T any](ch chan T, v T) {
	select {
	case ch <- v:
	default:
	}
}
