//go:build !windows

package browser

import "os"

// tie does nothing here: a browser that udone, killed, leaves running is
// for now ended by hand.
func tie(*os.Process) (func() error, error) {
	return func() error { return nil }, nil
}
