package npm

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/foalk-inc/udone/internal/ghpkg"
)

const gitLock = `{
  "version": "5",
  "git": {
    "github.com/acme/greet@git:v1.0.0": {
      "version": "1.0.0",
      "repo": "https://github.com/acme/greet.git",
      "tag": "v1.0.0",
      "commit": "1000000000000000000000000000000000000001",
      "hash": "h1:caOGQlPuBmA1S7QfQgUJgrWodWlyO4CHE31rIRA23Ao="
    }
  }
}
`

// A frozen resolve of a locked git dependency reads js.lock alone: no
// source, no resolver, and the lock comes back as it was.
func TestClient_Resolve_GitFrozen(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	client := NewClient(Registries{}, &fakeResolver{err: errors.New("asked the resolver")}, 0, "", slog.New(slog.DiscardHandler))

	packages, lock, err := client.Resolve(ctx, []string{"github.com/acme/greet@git:v1.0.0"}, []byte(gitLock), true)

	require.NoError(t, err)
	assert.Equal(t, gitLock, string(lock))
	require.Len(t, packages, 1)
	assert.Equal(t, "github.com/acme/greet@1.0.0", packages[0].ID)
	assert.Equal(t, "h1:caOGQlPuBmA1S7QfQgUJgrWodWlyO4CHE31rIRA23Ao=", packages[0].Dist.Integrity)
	assert.True(t, IsGit(packages[0]))
}

func TestClient_Resolve_GitFrozenMismatch(t *testing.T) {
	tests := map[string]struct {
		reqs    []string
		wantErr string
	}{
		"another range":       {reqs: []string{"github.com/acme/greet@git:v1.1.0"}, wantErr: "run udone tidy"},
		"no longer declared":  {reqs: nil, wantErr: "which package.json does not"},
		"declared under name": {reqs: []string{"hello@github:acme/greet#v1.0.0", "github.com/acme/greet@git:v1.0.0"}, wantErr: "js.lock has no hello@"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			client := NewClient(Registries{}, &fakeResolver{err: errors.New("asked the resolver")}, 0, "", slog.New(slog.DiscardHandler))

			_, _, err := client.Resolve(ctx, tt.reqs, []byte(gitLock), true)

			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

// Without EnableGit, which the "packages" experiment gives, a git dependency
// that is not locked is an error that says so.
func TestClient_Resolve_GitNotEnabled(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	client := NewClient(Registries{}, &fakeResolver{err: errors.New("asked the resolver")}, 0, "", slog.New(slog.DiscardHandler))

	_, _, err := client.Resolve(ctx, []string{"github.com/acme/greet@git:v1.0.0"}, nil, false)

	assert.ErrorContains(t, err, "udone.experiments")
}

// TestClient_Resolve_GitFrozenWithStaleNPM ensures that removing the last npm
// dependency from a project with a git dependency still fails frozen resolve
// when js.lock has stale npm specifiers.
func TestClient_Resolve_GitFrozenWithStaleNPM(t *testing.T) {
	staleLock := `{
  "version": "5",
  "specifiers": {
    "npm:foo@^1.0.0": "1.0.0"
  },
  "npm": {
    "foo@1.0.0": {}
  },
  "git": {
    "github.com/acme/greet@git:v1.0.0": {
      "version": "1.0.0",
      "repo": "https://github.com/acme/greet.git",
      "tag": "v1.0.0",
      "commit": "1000000000000000000000000000000000000001",
      "hash": "h1:caOGQlPuBmA1S7QfQgUJgrWodWlyO4CHE31rIRA23Ao="
    }
  }
}
`
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	errAsked := errors.New("asked the resolver")
	client := NewClient(Registries{}, &fakeResolver{err: errAsked}, 0, "", slog.New(slog.DiscardHandler))

	_, _, err := client.Resolve(ctx, []string{"github.com/acme/greet@git:v1.0.0"}, []byte(staleLock), true)

	assert.ErrorIs(t, err, errAsked)
}

func testSingleFilePack(tb testing.TB, filename, content string) (pack []byte, commitSHA string) {
	tb.Helper()
	hashObj := func(typ string, data []byte) string {
		h := sha1.New()
		h.Write([]byte(typ + " " + strconv.Itoa(len(data)) + "\x00"))
		h.Write(data)
		return hex.EncodeToString(h.Sum(nil))
	}
	blob := []byte(content)
	blobSHA, err := hex.DecodeString(hashObj("blob", blob))
	require.NoError(tb, err)

	var tree bytes.Buffer
	tree.WriteString("100644 " + filename + "\x00")
	tree.Write(blobSHA)
	treeBytes := tree.Bytes()

	commit := []byte("tree " + hashObj("tree", treeBytes) + "\nauthor A <a@example.com> 0 +0000\ncommitter A <a@example.com> 0 +0000\n\ninit\n")
	commitSHA = hashObj("commit", commit)

	type entry struct {
		typ  uint8
		data []byte
	}
	entries := []entry{{3, blob}, {2, treeBytes}, {1, commit}}
	var buf bytes.Buffer
	buf.WriteString("PACK")
	var hdr [8]byte
	binary.BigEndian.PutUint32(hdr[0:4], 2)
	binary.BigEndian.PutUint32(hdr[4:8], uint32(len(entries)))
	buf.Write(hdr[:])
	for _, e := range entries {
		sz := len(e.data)
		b := byte((e.typ << 4) | uint8(sz&0x0f))
		sz >>= 4
		for sz > 0 {
			buf.WriteByte(b | 0x80)
			b = byte(sz & 0x7f)
			sz >>= 7
		}
		buf.WriteByte(b)
		zw := zlib.NewWriter(&buf)
		_, err := zw.Write(e.data)
		require.NoError(tb, err)
		require.NoError(tb, zw.Close())
	}
	sum := sha1.Sum(buf.Bytes())
	buf.Write(sum[:])
	return buf.Bytes(), commitSHA
}

func TestClient_Resolve_GitRejectsAliasAndNameMismatch(t *testing.T) {
	pack, commit := testSingleFilePack(t, "package.json", `{"name":"wrong-name","exports":"./index.js"}`)
	pkt := func(s string) string { return fmt.Sprintf("%04x%s", len(s)+4, s) }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/acme/greet.git/info/refs":
			w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
			if _, err := w.Write([]byte(pkt("# service=git-upload-pack\n") + "0000" + pkt(commit+" refs/tags/v1.0.0\n") + "0000")); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		case "/acme/greet.git/git-upload-pack":
			var resp bytes.Buffer
			resp.WriteString(pkt("NAK\n"))
			resp.WriteString(pkt("\x01" + string(pack)))
			resp.WriteString("0000")
			if _, err := w.Write(resp.Bytes()); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	tests := map[string]struct {
		req     string
		wantErr string
	}{
		"alias":         {req: "greet@github:acme/greet#v1.0.0", wantErr: `"github.com/acme/greet": "git:v1.0.0"`},
		"name mismatch": {req: "github.com/acme/greet@git:v1.0.0", wantErr: `declares "name": "wrong-name", want "github.com/acme/greet"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			client := NewClient(Registries{}, &fakeResolver{err: errors.New("asked the resolver")}, 0, "", slog.New(slog.DiscardHandler))
			client.EnableGit(ghpkg.NewSource(map[string]string{"github.com": srv.URL}, srv.Client()))

			_, _, err := client.Resolve(ctx, []string{tt.req}, nil, false)

			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestClient_Fetch_PathConflict(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	client := NewClient(Registries{}, &fakeResolver{}, 0, "", slog.New(slog.DiscardHandler))
	tree := t.TempDir() + "/tree"

	err := client.Fetch(ctx, t.TempDir(), tree, []Package{
		{ID: "github.com@1.0.0", Name: "github.com", Version: "1.0.0"},
		{ID: "github.com/acme/greet@1.0.0", Name: "github.com/acme/greet", Version: "1.0.0", Dist: struct {
			Tarball   string `json:"tarball"`
			Integrity string `json:"integrity"`
		}{Integrity: "h1:abc="}},
	})

	assert.ErrorContains(t, err, "package path conflict")
}
