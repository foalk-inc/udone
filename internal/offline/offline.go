// Package offline refuses every request udone would make: udone -offline puts
// Transport in place of net/http's default, which every client of udone's
// uses, so that nothing reaches the network, and nothing added later can.
package offline

import (
	"errors"
	"fmt"
	"net/http"
)

// Err is what every refused request fails with. Asking again gives the same
// answer, so whoever retries stops at it.
var Err = errors.New("udone is offline")

// Transport refuses every request.
type Transport struct{}

var _ http.RoundTripper = Transport{}

// RoundTrip refuses req. net/http says which URL it was.
func (Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("%w, and this is not in the cache", Err)
}
