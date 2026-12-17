package npm_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foalk-inc/udone/internal/npm"
)

const gitLock = `{
  "version": "5",
  "git": {
    "greet@github:acme/greet#v1.0.0": {
      "version": "1.0.0",
      "repo": "https://github.com/acme/greet.git",
      "tag": "v1.0.0",
      "commit": "1000000000000000000000000000000000000001",
      "url": "https://codeload.github.com/acme/greet/tar.gz/1000000000000000000000000000000000000001",
      "hash": "h1:caOGQlPuBmA1S7QfQgUJgrWodWlyO4CHE31rIRA23Ao="
    }
  }
}
`

// A frozen resolve of a locked git dependency reads js.lock alone: no
// source, no resolver, and the lock comes back as it was.
func TestClient_Resolve_GitFrozen(t *testing.T) {
	client := npm.NewClient("", nil, 0, "", slog.New(slog.DiscardHandler))

	packages, lock, err := client.Resolve(t.Context(), []string{"greet@github:acme/greet#v1.0.0"}, []byte(gitLock), true)

	require.NoError(t, err)
	assert.Equal(t, gitLock, string(lock))
	require.Len(t, packages, 1)
	assert.Equal(t, "greet@1.0.0", packages[0].ID)
	assert.Equal(t, "h1:caOGQlPuBmA1S7QfQgUJgrWodWlyO4CHE31rIRA23Ao=", packages[0].Dist.Integrity)
	assert.True(t, npm.IsGit(packages[0]))
}

func TestClient_Resolve_GitFrozenMismatch(t *testing.T) {
	tests := map[string]struct {
		reqs    []string
		wantErr string
	}{
		"another range":       {reqs: []string{"greet@github:acme/greet#v1.1.0"}, wantErr: "run udone tidy"},
		"no longer declared":  {reqs: nil, wantErr: "which package.json does not"},
		"declared under name": {reqs: []string{"hello@github:acme/greet#v1.0.0", "greet@github:acme/greet#v1.0.0"}, wantErr: "js.lock has no hello@"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			client := npm.NewClient("", nil, 0, "", slog.New(slog.DiscardHandler))

			_, _, err := client.Resolve(t.Context(), tt.reqs, []byte(gitLock), true)

			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

// Without EnableGit, which UDONE_EXPERIMENTAL=1 gives, a git dependency
// that is not locked is an error that says so.
func TestClient_Resolve_GitNotEnabled(t *testing.T) {
	client := npm.NewClient("", nil, 0, "", slog.New(slog.DiscardHandler))

	_, _, err := client.Resolve(t.Context(), []string{"greet@github:acme/greet#v1.0.0"}, nil, false)

	assert.ErrorContains(t, err, "set UDONE_EXPERIMENTAL=1")
}
