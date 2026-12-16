package npm

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeResolver answers every request with answer, or fails with err.
type fakeResolver struct {
	answer string
	err    error
}

var _ resolver = (*fakeResolver)(nil)

func (f *fakeResolver) Resolve(context.Context, []byte, bool) ([]byte, error) {
	return []byte(f.answer), f.err
}

// fakeNamedResolver is a fakeResolver with an ID.
type fakeNamedResolver struct {
	fakeResolver
	id string
}

var _ named = (*fakeNamedResolver)(nil)

func (f *fakeNamedResolver) ID() string { return f.id }

func TestClient_Resolve_Kept(t *testing.T) {
	reqs, lock := []string{"greet@^1.0.0"}, []byte("lock")
	kept := t.TempDir()
	r := &fakeNamedResolver{fakeResolver: fakeResolver{answer: `{"packages":[{"id":"greet@1.2.0"}],"lock":"first"}`}, id: "v1"}
	client := NewClient(Registry, r, 0, kept, slog.New(slog.DiscardHandler))

	_, first, err := client.Resolve(t.Context(), reqs, lock, true)

	require.NoError(t, err)
	assert.Equal(t, "first", string(first))
	r.answer = `{"packages":[{"id":"greet@1.2.0"}],"lock":"second"}`
	packages, again, err := client.Resolve(t.Context(), reqs, lock, true)
	require.NoError(t, err)
	assert.Equal(t, "first", string(again), "the same frozen lock is read, not resolved")
	require.Len(t, packages, 1)
	assert.Equal(t, "greet@1.2.0", packages[0].ID)
	tests := map[string]struct {
		client *Client
		reqs   []string
		lock   []byte
		frozen bool
	}{
		"not frozen":       {client: client, reqs: reqs, lock: lock, frozen: false},
		"another lock":     {client: client, reqs: reqs, lock: []byte("other lock"), frozen: true},
		"other reqs":       {client: client, reqs: []string{"greet@^1.1.0"}, lock: lock, frozen: true},
		"another resolver": {client: NewClient(Registry, &fakeNamedResolver{fakeResolver: r.fakeResolver, id: "v2"}, 0, kept, slog.New(slog.DiscardHandler)), reqs: reqs, lock: lock, frozen: true},
		"no directory":     {client: NewClient(Registry, r, 0, "", slog.New(slog.DiscardHandler)), reqs: reqs, lock: lock, frozen: true},
		"no ID":            {client: NewClient(Registry, &r.fakeResolver, 0, kept, slog.New(slog.DiscardHandler)), reqs: reqs, lock: lock, frozen: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, got, err := tt.client.Resolve(t.Context(), tt.reqs, tt.lock, tt.frozen)

			require.NoError(t, err)
			assert.Equal(t, "second", string(got))
		})
	}
}

func TestClient_Resolve_FromLock(t *testing.T) {
	lock, err := os.ReadFile(filepath.Join("..", "..", "examples", "react", "js.lock"))
	require.NoError(t, err)
	manifest, err := os.ReadFile(filepath.Join("..", "..", "examples", "react", "package.json"))
	require.NoError(t, err)
	declared, err := ParseManifest(manifest)
	require.NoError(t, err)
	client := NewClient(Registry, &fakeResolver{err: errors.New("asked the resolver")}, 0, "", slog.New(slog.DiscardHandler))

	packages, written, err := client.Resolve(t.Context(), declared.Reqs(), lock, true)

	require.NoError(t, err, "a frozen resolve of a lock udone wrote needs no resolver")
	assert.Len(t, packages, 7)
	assert.Equal(t, strings.ReplaceAll(string(lock), "\r\n", "\n"), string(written))

	_, _, err = client.Resolve(t.Context(), declared.Reqs(), lock, false)

	assert.ErrorContains(t, err, "asked the resolver", "tidy still asks")
}
