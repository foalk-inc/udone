package offline

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bodyTracker struct {
	*strings.Reader
	closed bool
}

func (b *bodyTracker) Close() error {
	b.closed = true
	return nil
}

func TestTransport_RoundTrip(t *testing.T) {
	var reached atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached.Store(true) }))
	defer server.Close()
	body := &bodyTracker{Reader: strings.NewReader("payload")}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+"/react", body)
	require.NoError(t, err)

	res, err := (&http.Client{Transport: Transport{}}).Do(req)
	if res != nil {
		require.NoError(t, res.Body.Close())
	}

	assert.ErrorIs(t, err, Err)
	assert.ErrorContains(t, err, server.URL+"/react")
	assert.False(t, reached.Load())
	assert.True(t, body.closed, "RoundTrip must close req.Body per http.RoundTripper contract")
}
