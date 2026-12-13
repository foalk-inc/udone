package testrun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// direct is the HTTP client for the browser's DevTools endpoint. It is not
// net/http's default, which -offline replaces: connecting to a browser,
// one udone started or the one UDONE_BROWSER names, fetches nothing.
var direct = &http.Client{Transport: &http.Transport{}}

// parseEndpoint reads UDONE_BROWSER: a browser's DevTools endpoint, either
// its WebSocket URL, ws://host:port/devtools/browser/…, or the address of
// its HTTP endpoint, http://host:port, which names the WebSocket URL at
// /json/version.
func parseEndpoint(value string) (*url.URL, error) {
	u, err := url.Parse(value)
	if err == nil {
		switch {
		case u.Scheme != "ws" && u.Scheme != "wss" && u.Scheme != "http" && u.Scheme != "https":
			err = fmt.Errorf("the scheme %q is neither ws nor http", u.Scheme)
		case u.Host == "":
			err = errors.New("no host")
		}
	}
	if err != nil {
		return nil, fmt.Errorf("UDONE_BROWSER=%s is not a DevTools endpoint, ws://host:port/devtools/browser/… or http://host:port: %w", value, err)
	}
	return u, nil
}

// connectBrowser connects to the running browser whose endpoint is u. A
// browser at an HTTP endpoint may still be starting, as one in a service
// container does, so it is asked until it answers or browserStartTimeout
// passes.
func connectBrowser(ctx context.Context, u *url.URL) (*browser, error) {
	ws := u.String()
	if u.Scheme == "http" || u.Scheme == "https" {
		var err error
		if ws, err = versionEndpoint(ctx, u); err != nil {
			return nil, err
		}
	}
	c, err := dialCDP(ctx, ws)
	if err != nil {
		return nil, fmt.Errorf("UDONE_BROWSER=%s: %w", u, err)
	}
	return &browser{cdp: c, exited: make(chan struct{})}, nil
}

// versionEndpoint is the WebSocket URL that the browser at u names at
// /json/version, at the host u has: the browser names the one it listens
// at, which may not be how it is reached, from outside its container say.
func versionEndpoint(ctx context.Context, u *url.URL) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, browserStartTimeout)
	defer cancel()
	version := u.JoinPath("json", "version").String()
	for {
		ws, err := askVersion(ctx, version)
		if err == nil {
			parsed, err := url.Parse(ws)
			if err != nil || (parsed.Scheme != "ws" && parsed.Scheme != "wss") {
				return "", fmt.Errorf("UDONE_BROWSER: %s names %q, not a WebSocket URL", version, ws)
			}
			parsed.Host = u.Host
			if u.Scheme == "https" {
				parsed.Scheme = "wss"
			}
			return parsed.String(), nil
		}
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("UDONE_BROWSER: %s: %w", version, err)
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func askVersion(ctx context.Context, version string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, version, nil)
	if err != nil {
		return "", err
	}
	res, err := direct.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }() // not actionable: only read
	if res.StatusCode != http.StatusOK {
		return "", errors.New(res.Status)
	}
	var v struct {
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(res.Body).Decode(&v); err != nil {
		return "", err
	}
	if v.WebSocketDebuggerURL == "" {
		return "", errors.New("no webSocketDebuggerUrl")
	}
	return v.WebSocketDebuggerURL, nil
}
