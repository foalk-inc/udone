package browsertest

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/foalk-inc/udone/internal/offline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnreachable(t *testing.T) {
	_, dial := net.Dial("tcp", "127.0.0.1:1")
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1:1/a.zip", nil)
	require.NoError(t, err)
	res, refused := http.DefaultClient.Do(req)
	if res != nil {
		assert.NoError(t, res.Body.Close())
	}

	assert.True(t, Unreachable(dial), "%v", dial)
	assert.True(t, Unreachable(refused), "%v", refused)
	assert.True(t, Unreachable(fmt.Errorf("x: %w", offline.Err)))
	assert.False(t, Unreachable(errors.New("https://x/a.zip has the hash 1, not the pinned 2, so it was not unpacked")), "a wrong pin fails the test")
	assert.False(t, Unreachable(nil))
}
