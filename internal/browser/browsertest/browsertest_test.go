package browsertest

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"

	"github.com/foalk-inc/udone/internal/offline"
	"github.com/stretchr/testify/assert"
)

func TestUnreachable(t *testing.T) {
	_, dial := net.Dial("tcp", "127.0.0.1:1")
	_, refused := http.Get("http://127.0.0.1:1/a.zip") //nolint:bodyclose,noctx // refused: there is no body

	assert.True(t, Unreachable(dial), "%v", dial)
	assert.True(t, Unreachable(refused), "%v", refused)
	assert.True(t, Unreachable(fmt.Errorf("x: %w", offline.Err)))
	assert.False(t, Unreachable(errors.New("https://x/a.zip has the hash 1, not the pinned 2, so it was not unpacked")), "a wrong pin fails the test")
	assert.False(t, Unreachable(nil))
}
