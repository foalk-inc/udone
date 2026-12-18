package ghpkg

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The smoke tests reach real git hosts, so they run only with UDONE_SMOKE
// set: every night, and on a change to this package (.github/workflows/smoke.yml).
// The local tests serve git http-backend; these catch what only a host does,
// such as GitHub answering 401 for a path that is no repository.

func skipUnlessSmoke(tb testing.TB) {
	tb.Helper()
	if os.Getenv("UDONE_SMOKE") == "" {
		tb.Skip("set UDONE_SMOKE=1 to reach real git hosts")
	}
}

func TestSource_Smoke_Tags(t *testing.T) {
	skipUnlessSmoke(t)
	tests := map[string]struct {
		pkg, tag string
	}{
		"github":   {pkg: "github.com/sindresorhus/escape-string-regexp", tag: "v5.0.0"},
		"gitlab":   {pkg: "gitlab.com/gitlab-org/gitlab-svgs", tag: "v3.0.0"},
		"codeberg": {pkg: "codeberg.org/forgejo/forgejo", tag: "v1.0.0"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			src := NewSource(nil, nil)
			src.git = "" // HTTP alone must find a public repository
			spec, err := ParseSpec(tt.pkg, "git:*")
			require.NoError(t, err)

			_, subdir, tags, err := src.Discover(ctx, spec, nil)

			require.NoError(t, err)
			assert.Empty(t, subdir)
			assert.Contains(t, tags, tt.tag)
		})
	}
}

// A path below a repository, as a monorepo package's, is found by probing up
// past the host's 404 and 401 answers.
func TestSource_Smoke_DiscoverParent(t *testing.T) {
	skipUnlessSmoke(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	src := NewSource(nil, nil)
	src.git = ""
	spec, err := ParseSpec("github.com/sindresorhus/escape-string-regexp/packages/none", "git:*")
	require.NoError(t, err)

	repoURL, subdir, _, err := src.Discover(ctx, spec, nil)

	require.NoError(t, err)
	assert.Equal(t, "https://github.com/sindresorhus/escape-string-regexp.git", repoURL)
	assert.Equal(t, "packages/none", subdir)
}

// The built-in fetch and the user's git give packs that hash the same.
func TestSource_Smoke_FetchPack(t *testing.T) {
	skipUnlessSmoke(t)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	src := NewSource(nil, nil)
	spec, err := ParseSpec("github.com/sindresorhus/escape-string-regexp", "git:^5.0.0")
	require.NoError(t, err)
	repoURL, subdir, tags, err := src.Discover(ctx, spec, nil)
	require.NoError(t, err)
	_, ref, _, err := spec.Pick(tags, subdir)
	require.NoError(t, err)

	pack, err := src.fetchPackHTTP(ctx, repoURL, ref.RefSHA)
	require.NoError(t, err)
	sum, manifest, _, err := Hash(pack, ref.RefSHA, ref.CommitSHA, subdir)
	require.NoError(t, err)
	assert.Contains(t, string(manifest), "escape-string-regexp")

	if src.git == "" {
		t.Skip("git not found in PATH")
	}
	viaGit, err := src.fetchPackGit(ctx, repoURL, ref.RefSHA)
	require.NoError(t, err)
	gitSum, _, _, err := Hash(viaGit, ref.RefSHA, ref.CommitSHA, subdir)
	require.NoError(t, err)
	assert.Equal(t, sum, gitSum)
}
