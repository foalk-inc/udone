// Package browsertest gives tests a browser: chrome-headless-shell, as udone
// starts it, or a fake that answers the DevTools protocol.
package browsertest

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/browser"
	"github.com/foalk-inc/udone/internal/offline"
)

// Cache is udone's cache, where chrome-headless-shell is kept: UDONE_CACHE,
// or the user's. The test is skipped if there is none.
func Cache(tb testing.TB) string {
	tb.Helper()
	if cache := os.Getenv("UDONE_CACHE"); cache != "" {
		return cache
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		tb.Skip(err)
	}
	return filepath.Join(dir, "udone")
}

// Launch starts chrome-headless-shell as udone does, fetching it into Cache
// first if it is not there. The test is skipped if it cannot be fetched,
// offline or on a platform it has no build for, and fails if what it
// fetched is not the pinned zip or the browser does not start. The caller
// stops it.
func Launch(tb testing.TB) *browser.Browser {
	tb.Helper()
	cache := Cache(tb)
	b, err := browser.Launch(tb.Context(), browser.Options{CacheDir: cache, Notef: func(format string, args ...any) {
		tb.Logf(format+" into "+cache, args...)
	}})
	if Unreachable(err) || errors.Is(err, browser.ErrNoBuild) {
		tb.Skip(err)
	}
	if err != nil {
		tb.Fatal(err)
	}
	return b
}

// Unreachable reports whether err is the network's, not the download's.
func Unreachable(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) || errors.Is(err, offline.Err)
}
