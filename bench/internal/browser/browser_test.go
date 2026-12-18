package browser_test

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/foalk-inc/udone/bench/internal/browser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeChrome is the environment variable that makes the test binary stand in
// for Chrome, behaving as its value says: "exit" exits before it listens,
// "close" closes the connection on any call but Browser.getVersion, and
// "error" answers such a call with errorMessage.
const fakeChrome = "BROWSER_TEST_FAKE_CHROME"

// errorMessage is what the fake's errors say, with what %q would not write
// as JSON.
const errorMessage = "no \x01 such \"context\" é"

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeChrome); mode != "" {
		if err := serveFake(mode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// serveFake answers the DevTools protocol as mode says, until it is killed.
func serveFake(mode string) error {
	if mode == "exit" {
		return nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "DevTools listening on ws://%s/devtools/browser/fake\n", ln.Addr())
	return http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow() //nolint:errcheck // the fake ends with the test
		for {
			var m struct {
				ID     int64  `json:"id"`
				Method string `json:"method"`
			}
			if err := wsjson.Read(r.Context(), conn, &m); err != nil {
				return
			}
			var reply map[string]any
			switch {
			case m.Method == "Browser.getVersion":
				reply = map[string]any{"id": m.ID, "result": map[string]any{"product": "Fake/1"}}
			case mode == "error":
				reply = map[string]any{"id": m.ID, "error": map[string]any{"message": errorMessage}}
			default:
				return
			}
			if err := wsjson.Write(r.Context(), conn, reply); err != nil {
				return
			}
		}
	}))
}

func TestLaunch_Exited(t *testing.T) {
	t.Setenv(fakeChrome, "exit")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	_, err := browser.Launch(ctx, os.Args[0])

	assert.ErrorContains(t, err, "the browser exited before it started")
}

func TestBrowser_Open_Fails(t *testing.T) {
	tests := map[string]struct {
		mode    string
		wantErr string
	}{
		"the connection closes": {mode: "close", wantErr: "Target.createBrowserContext: the browser closed the connection"},
		"an error":              {mode: "error", wantErr: "Target.createBrowserContext: " + errorMessage},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Setenv(fakeChrome, tt.mode)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			b, err := browser.Launch(ctx, os.Args[0])
			require.NoError(t, err)
			defer b.Close()

			_, err = b.Open(ctx, "about:blank")

			assert.EqualError(t, err, tt.wantErr)
		})
	}
}
