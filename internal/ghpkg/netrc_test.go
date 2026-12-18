package ghpkg

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseNetrc(t *testing.T) {
	tests := map[string]struct {
		input    string
		expected []netrcEntry
	}{
		"one line": {
			input:    "machine a.test login u password p\n",
			expected: []netrcEntry{{machine: "a.test", login: "u", password: "p"}},
		},
		"tokens across lines and CRLF": {
			input:    "machine a.test\r\n  login u\r\n  password p\r\n",
			expected: []netrcEntry{{machine: "a.test", login: "u", password: "p"}},
		},
		"account ignored": {
			input:    "machine a.test account x login u password p\n",
			expected: []netrcEntry{{machine: "a.test", login: "u", password: "p"}},
		},
		"entry without password left out": {
			input:    "machine a.test login u\nmachine b.test login v password q\n",
			expected: []netrcEntry{{machine: "b.test", login: "v", password: "q"}},
		},
		"macdef body skipped": {
			input: "macdef init\nmachine evil.test login x password y\n\n" +
				"machine a.test login u password p\n",
			expected: []netrcEntry{{machine: "a.test", login: "u", password: "p"}},
		},
		"default and what follows ignored": {
			input: "machine a.test login u password p\ndefault login d password dp\n" +
				"machine b.test login v password q\n",
			expected: []netrcEntry{{machine: "a.test", login: "u", password: "p"}},
		},
		"empty": {input: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.expected, parseNetrc(tt.input))
		})
	}
}

func TestSource_useNetrc_MissingFile(t *testing.T) {
	src := NewSource(nil, nil)

	err := src.useNetrc(filepath.Join(t.TempDir(), "missing"))

	require.NoError(t, err)
	assert.Nil(t, src.netrc)
}

func TestSource_UseDefaultNetrc(t *testing.T) {
	path := filepath.Join(t.TempDir(), "netrc")
	require.NoError(t, os.WriteFile(path, []byte("machine example.test login u password p\n"), 0o600))
	t.Setenv("NETRC", path)
	src := NewSource(nil, nil)

	require.NoError(t, src.UseDefaultNetrc())

	assert.Equal(t, []netrcEntry{{machine: "example.test", login: "u", password: "p"}}, src.netrc)
}

func TestSource_useNetrc_HTTPBasicAuth(t *testing.T) {
	sha := strings.Repeat("a", 40)
	var gotAuth string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		user, pass, ok := r.BasicAuth()
		if !ok || user != "user" || pass != "secret" {
			w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/acme/greet.git/info/refs" {
			http.NotFound(w, r)
			return
		}
		body := pkt("# service=git-upload-pack\n") + "0000" + pkt(sha+" refs/tags/v1.0.0\n") + "0000"
		if _, err := w.Write([]byte(body)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	t.Cleanup(srv.Close)

	netrcPath := filepath.Join(t.TempDir(), "netrc")
	require.NoError(t, os.WriteFile(netrcPath, []byte("machine 127.0.0.1 login user password secret\n"), 0o600))
	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	require.NoError(t, src.useNetrc(netrcPath))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	spec, err := ParseSpec("github.com/acme/greet", "git:^1.0.0")
	require.NoError(t, err)

	repoURL, subdir, tags, err := src.Discover(ctx, spec, nil)

	require.NoError(t, err)
	assert.Equal(t, srv.URL+"/acme/greet.git", repoURL)
	assert.Empty(t, subdir)
	assert.Contains(t, tags, "v1.0.0")
	assert.NotEmpty(t, gotAuth)
}

func TestSource_useNetrc_WrongHostNotSent(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	netrcPath := filepath.Join(t.TempDir(), "netrc")
	require.NoError(t, os.WriteFile(netrcPath, []byte("machine github.com login user password secret\n"), 0o600))
	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	src.git = "" // keep this an HTTP-only check
	require.NoError(t, src.useNetrc(netrcPath))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	spec, err := ParseSpec("github.com/acme/greet", "git:^1.0.0")
	require.NoError(t, err)

	_, _, _, err = src.Discover(ctx, spec, nil)
	assert.ErrorContains(t, err, "401")
}

func TestSource_useNetrc_NotSentOverHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	netrcPath := filepath.Join(t.TempDir(), "netrc")
	require.NoError(t, os.WriteFile(netrcPath, []byte("machine 127.0.0.1 login user password secret\n"), 0o600))
	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	src.git = "" // keep this an HTTP-only check
	require.NoError(t, src.useNetrc(netrcPath))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	spec, err := ParseSpec("github.com/acme/greet", "git:^1.0.0")
	require.NoError(t, err)

	_, _, _, err = src.Discover(ctx, spec, nil)
	assert.ErrorContains(t, err, "401")
}
