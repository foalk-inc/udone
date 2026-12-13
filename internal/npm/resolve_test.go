package npm

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeResolver answers every request with answer.
type fakeResolver struct{ answer string }

var _ resolver = (*fakeResolver)(nil)

func (f *fakeResolver) Resolve(context.Context, []byte, bool) ([]byte, error) {
	return []byte(f.answer), nil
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
