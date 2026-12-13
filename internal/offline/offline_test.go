package offline

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransport_RoundTrip(t *testing.T) {
	reached := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer server.Close()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL+"/react", nil)
	require.NoError(t, err)

	res, err := (&http.Client{Transport: Transport{}}).Do(req)
	if res != nil {
		require.NoError(t, res.Body.Close())
	}

	assert.ErrorIs(t, err, Err)
	assert.ErrorContains(t, err, server.URL+"/react")
	assert.False(t, reached)
}
