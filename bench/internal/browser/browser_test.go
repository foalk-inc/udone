package browser

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func dialFakeCDP(tb testing.TB, handler func(conn *websocket.Conn)) *Browser {
	tb.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		handler(conn)
	}))
	tb.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.Dial(tb.Context(), wsURL, nil)
	require.NoError(tb, err)
	b := &Browser{conn: conn, done: make(chan struct{}), waiting: map[int64]chan cdpReply{}}
	go b.read()
	tb.Cleanup(func() {
		_ = conn.CloseNow()
		<-b.done
	})
	return b
}

func TestBrowser_Call_CDPErrorWithControlChars(t *testing.T) {
	wantMsg := "bad\x00\a\"quote\"\nline"
	b := dialFakeCDP(t, func(conn *websocket.Conn) {
		var req map[string]any
		if err := wsjson.Read(context.Background(), conn, &req); err != nil {
			return
		}
		_ = wsjson.Write(context.Background(), conn, map[string]any{
			"id":    req["id"],
			"error": map[string]any{"message": wantMsg},
		})
	})

	err := b.Call(t.Context(), "", "Browser.getVersion", nil, nil)

	assert.EqualError(t, err, "Browser.getVersion: "+wantMsg)
}

func TestBrowser_Call_ResultWithErrorField(t *testing.T) {
	b := dialFakeCDP(t, func(conn *websocket.Conn) {
		var req map[string]any
		if err := wsjson.Read(context.Background(), conn, &req); err != nil {
			return
		}
		_ = wsjson.Write(context.Background(), conn, map[string]any{
			"id":     req["id"],
			"result": map[string]any{"error": "plain value"},
		})
	})

	var out struct {
		Error string `json:"error"`
	}
	require.NoError(t, b.Call(t.Context(), "", "Runtime.evaluate", nil, &out))
	assert.Equal(t, "plain value", out.Error)
}

func TestBrowser_Call_DisconnectUnblocks(t *testing.T) {
	b := dialFakeCDP(t, func(conn *websocket.Conn) {
		_ = conn.Close(websocket.StatusNormalClosure, "bye")
	})
	<-b.done

	err := b.Call(t.Context(), "", "Browser.getVersion", nil, nil)
	assert.ErrorContains(t, err, "closed")

	(&Page{b: b, context: "ctx"}).Close()
	b.mu.Lock()
	assert.Empty(t, b.waiting)
	b.mu.Unlock()
}

func TestBrowser_Call_CanceledCleansWaiter(t *testing.T) {
	b := dialFakeCDP(t, func(conn *websocket.Conn) {
		<-t.Context().Done()
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := b.Call(ctx, "", "Browser.getVersion", nil, nil)

	assert.ErrorIs(t, err, context.Canceled)
	b.mu.Lock()
	assert.Empty(t, b.waiting)
	b.mu.Unlock()
}

func TestBrowser_SetEventHandler(t *testing.T) {
	got := make(chan struct {
		method, session string
		params          string
	}, 1)
	ready := make(chan struct{})
	b := dialFakeCDP(t, func(conn *websocket.Conn) {
		<-ready // the handler is set before the event is sent
		_ = wsjson.Write(context.Background(), conn, map[string]any{
			"method":    "Network.loadingFinished",
			"sessionId": "s1",
			"params":    map[string]any{"encodedDataLength": 42},
		})
		<-t.Context().Done()
	})
	b.SetEventHandler(func(method, sessionID string, params json.RawMessage) {
		got <- struct {
			method, session string
			params          string
		}{method: method, session: sessionID, params: string(params)}
	})
	close(ready)

	ev := <-got
	assert.Equal(t, "Network.loadingFinished", ev.method)
	assert.Equal(t, "s1", ev.session)
	assert.JSONEq(t, `{"encodedDataLength":42}`, ev.params)
}
