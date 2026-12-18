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
	data := []byte(`
# comment
machine Example.COM
  login "a b"
  password p\ ass
machine other login u password p
macdef init
  machine ignored
  login nope

machine third
  account acct
  login t
  password secret
default login fallback password dpass
machine after-default login x password y
`)
	n, err := parseNetrc(data)
	require.NoError(t, err)

	tests := map[string]struct {
		host            string
		login, password string
		ok              bool
	}{
		"lowercase machine lookup": {host: "example.com", login: "a b", password: "p ass", ok: true},
		"plain machine":            {host: "other", login: "u", password: "p", ok: true},
		"account token ignored":    {host: "third", login: "t", password: "secret", ok: true},
		"macdef body skipped":      {host: "ignored"},
		"default not used":         {host: "unknown.test"},
		"machine after default":    {host: "after-default"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			login, password, ok := n.credentials(tt.host)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.login, login)
			assert.Equal(t, tt.password, password)
		})
	}
}

func TestParseNetrc_Errors(t *testing.T) {
	tests := map[string]struct {
		input   string
		wantErr string
	}{
		"missing machine name":     {input: "machine", wantErr: `"machine" without a name`},
		"login before machine":     {input: "login u", wantErr: `"login" before machine`},
		"missing login value":      {input: "machine x login", wantErr: `"login" without a value`},
		"missing macdef name":      {input: "macdef", wantErr: `"macdef" without a name`},
		"unexpected token":         {input: "machine x bogus", wantErr: `unexpected token "bogus"`},
		"unterminated quoted name": {input: `machine "x`, wantErr: "unterminated quoted string"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := parseNetrc([]byte(tt.input))
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestSource_UseNetrc_MissingFile(t *testing.T) {
	src := NewSource(nil, nil)

	err := src.UseNetrc(filepath.Join(t.TempDir(), "missing"))

	require.NoError(t, err)
	assert.Nil(t, src.netrc)
}

func TestSource_UseDefaultNetrc(t *testing.T) {
	path := filepath.Join(t.TempDir(), "netrc")
	require.NoError(t, os.WriteFile(path, []byte("machine example.test login u password p\n"), 0o600))
	t.Setenv("NETRC", path)
	src := NewSource(nil, nil)

	require.NoError(t, src.UseDefaultNetrc())

	login, password, ok := src.netrc.credentials("example.test")
	assert.True(t, ok)
	assert.Equal(t, "u", login)
	assert.Equal(t, "p", password)
}

func TestSource_UseNetrc_HTTPBasicAuth(t *testing.T) {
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
	require.NoError(t, src.UseNetrc(netrcPath))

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

func TestSource_UseNetrc_WrongHostNotSent(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	netrcPath := filepath.Join(t.TempDir(), "netrc")
	require.NoError(t, os.WriteFile(netrcPath, []byte("machine github.com login user password secret\n"), 0o600))
	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	src.git = "" // keep this an HTTP-only check
	require.NoError(t, src.UseNetrc(netrcPath))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	spec, err := ParseSpec("github.com/acme/greet", "git:^1.0.0")
	require.NoError(t, err)

	_, _, _, err = src.Discover(ctx, spec, nil)
	assert.ErrorContains(t, err, "401")
}

func TestSource_UseNetrc_NotSentOverHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"))
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	netrcPath := filepath.Join(t.TempDir(), "netrc")
	require.NoError(t, os.WriteFile(netrcPath, []byte("machine 127.0.0.1 login user password secret\n"), 0o600))
	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	src.git = "" // keep this an HTTP-only check
	require.NoError(t, src.UseNetrc(netrcPath))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	spec, err := ParseSpec("github.com/acme/greet", "git:^1.0.0")
	require.NoError(t, err)

	_, _, _, err = src.Discover(ctx, spec, nil)
	assert.ErrorContains(t, err, "401")
}
