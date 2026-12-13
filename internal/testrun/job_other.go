//go:build !windows

package testrun

import "os"

// tie does nothing here: a browser that udone, killed, leaves running is
// for now ended by hand.
func tie(*os.Process) (func(), error) {
	return func() {}, nil
}
