package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPreloadLink(t *testing.T) {
	tests := map[string]struct {
		html string
		want string
	}{
		"links go, the rest stays": {
			html: `<head><link rel="modulepreload" href="./a.js"><link rel="modulepreload" href="https://x/b.js" integrity="sha384-1" crossorigin="anonymous"><script type="module" src="./main.js"></script></head>`,
			want: `<head><script type="module" src="./main.js"></script></head>`,
		},
		"no links": {html: `<head></head>`, want: `<head></head>`},
		"a stylesheet is not one": {
			html: `<link rel="stylesheet" href="./a.css">`,
			want: `<link rel="stylesheet" href="./a.css">`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(preloadLink.ReplaceAll([]byte(tt.html), nil)))
		})
	}
}
