package testrun

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// cdp is a connection to a Chromium browser over the Chrome DevTools
// Protocol, enough to open pages and close them: what the tests say comes
// back over udone's own WebSocket, not over this one.
type cdp struct {
	conn *websocket.Conn

	mu      sync.Mutex
	next    int64
	waiting map[int64]chan cdpReply
	err     error // why the connection ended, once it has
}

type cdpReply struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// dialCDP connects to the browser's endpoint, ws://…/devtools/browser/….
// The connection lasts until ctx is done or close is called.
func dialCDP(ctx context.Context, url string) (*cdp, error) {
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPClient: direct}) //nolint:bodyclose // the library closes it
	if err != nil {
		return nil, fmt.Errorf("connect to the browser: %w", err)
	}
	conn.SetReadLimit(-1)
	c := &cdp{conn: conn, waiting: map[int64]chan cdpReply{}}
	go c.read(context.WithoutCancel(ctx))
	return c, nil
}

// read hands each reply to its call, and drops the events, until the
// connection ends.
func (c *cdp) read(ctx context.Context) {
	for {
		var r cdpReply
		if err := wsjson.Read(ctx, c.conn, &r); err != nil {
			c.mu.Lock()
			c.err = err
			for id, ch := range c.waiting {
				close(ch)
				delete(c.waiting, id)
			}
			c.mu.Unlock()
			return
		}
		if r.ID == 0 {
			continue // an event
		}
		c.mu.Lock()
		ch := c.waiting[r.ID]
		delete(c.waiting, r.ID)
		c.mu.Unlock()
		if ch != nil {
			ch <- r
		}
	}
}

// call sends the command method with params and decodes its result into
// result, which may be nil.
func (c *cdp) call(ctx context.Context, method string, params, result any) error {
	ch := make(chan cdpReply, 1)
	c.mu.Lock()
	if c.err != nil {
		err := c.err
		c.mu.Unlock()
		return fmt.Errorf("%s: the browser has gone: %w", method, err)
	}
	c.next++
	id := c.next
	c.waiting[id] = ch
	c.mu.Unlock()
	if params == nil {
		params = struct{}{}
	}
	if err := wsjson.Write(ctx, c.conn, map[string]any{"id": id, "method": method, "params": params}); err != nil {
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
		return fmt.Errorf("%s: %w", method, err)
	}
	select {
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.waiting, id)
		c.mu.Unlock()
		return fmt.Errorf("%s: %w", method, ctx.Err())
	case r, ok := <-ch:
		if !ok {
			return fmt.Errorf("%s: the browser has gone", method)
		}
		if r.Error != nil {
			return fmt.Errorf("%s: %s", method, r.Error.Message)
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(r.Result, result)
	}
}

// close ends the connection, which the browser may have ended already.
func (c *cdp) close() {
	_ = c.conn.CloseNow() // not actionable: the browser is being stopped
}
