package ghpkg

import (
	"context"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/mod/sumdb/dirhash"
)

func startGitHTTPServer(tb testing.TB, projectRoot string) *httptest.Server {
	tb.Helper()
	gitBin, err := exec.LookPath("git")
	if err != nil {
		tb.Skip("git binary not found in PATH")
	}
	handler := &cgi.Handler{
		Path: gitBin,
		Args: []string{"http-backend"},
		Env: []string{
			"GIT_PROJECT_ROOT=" + projectRoot,
			"GIT_HTTP_EXPORT_ALL=1",
		},
		InheritEnv: []string{"PATH", "SystemRoot", "COMSPEC", "TEMP", "TMP", "HOME", "USERPROFILE"},
	}
	srv := httptest.NewServer(handler)
	tb.Cleanup(srv.Close)
	return srv
}

func createBareGitRepo(tb testing.TB, root, repoRel string, setup func(workDir string, git func(dir string, args ...string) string)) {
	tb.Helper()
	gitBin, err := exec.LookPath("git")
	if err != nil {
		tb.Skip("git binary not found in PATH")
	}
	emptyCfg := filepath.Join(tb.TempDir(), "gitconfig")
	require.NoError(tb, os.WriteFile(emptyCfg, nil, 0o644))

	git := func(dir string, args ...string) string {
		tb.Helper()
		cmd := exec.Command(gitBin, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_CONFIG_NOSYSTEM=1",
			"GIT_CONFIG_GLOBAL="+emptyCfg,
			"GIT_AUTHOR_NAME=Test Author",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test Committer",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		out, err := cmd.CombinedOutput()
		require.NoError(tb, err, "git %s failed:\n%s", strings.Join(args, " "), string(out))
		return strings.TrimSpace(string(out))
	}

	workDir := tb.TempDir()
	git(workDir, "init")
	setup(workDir, git)

	bareDir := filepath.Join(root, filepath.FromSlash(repoRel)+".git")
	require.NoError(tb, os.MkdirAll(filepath.Dir(bareDir), 0o755))
	git(root, "clone", "--bare", workDir, bareDir)
	git(bareDir, "gc", "--aggressive", "--prune=now")
	git(bareDir, "update-server-info")
}

func writeTestFile(tb testing.TB, path, content string) {
	tb.Helper()
	require.NoError(tb, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(tb, os.WriteFile(path, []byte(content), 0o644))
}

func TestSource_RealGit_TagsAndDeltas(t *testing.T) {
	tests := map[string]struct {
		host string
		path string
	}{
		"two segment repo": {
			host: "github.com",
			path: "acme/greet",
		},
		"nested gitlab group": {
			host: "gitlab.com",
			path: "org/team/sub/greet",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			pkgName := tc.host + "/" + tc.path
			baseText := strings.Repeat("export const line = 'hello world from git';\n", 120)

			var v100Commit, v110Commit, v110TagObj string
			createBareGitRepo(t, root, tc.path, func(workDir string, git func(string, ...string) string) {
				writeTestFile(t, filepath.Join(workDir, "package.json"),
					`{"name":"`+pkgName+`","version":"1.0.0","type":"module","exports":"./src/index.ts"}`)
				writeTestFile(t, filepath.Join(workDir, "src/index.ts"), baseText+"export const ver = '1.0.0';\n")
				git(workDir, "add", "-A")
				git(workDir, "commit", "-m", "v1.0.0")
				git(workDir, "tag", "v1.0.0")
				v100Commit = git(workDir, "rev-parse", "HEAD")

				for i := 1; i <= 3; i++ {
					writeTestFile(t, filepath.Join(workDir, "src/index.ts"),
						baseText+"export const ver = '1.1.0-wip-"+string(rune('0'+i))+"';\n")
					git(workDir, "add", "-A")
					git(workDir, "commit", "-m", "wip")
				}

				writeTestFile(t, filepath.Join(workDir, "package.json"),
					`{"name":"`+pkgName+`","version":"1.1.0","type":"module","exports":"./src/index.ts"}`)
				writeTestFile(t, filepath.Join(workDir, "src/index.ts"), baseText+"export const ver = '1.1.0';\n")
				git(workDir, "add", "-A")
				git(workDir, "commit", "-m", "v1.1.0")
				git(workDir, "tag", "-a", "v1.1.0", "-m", "release v1.1.0")
				v110Commit = git(workDir, "rev-parse", "HEAD")
				v110TagObj = git(workDir, "rev-parse", "refs/tags/v1.1.0")
			})

			srv := startGitHTTPServer(t, root)
			src := NewSource(map[string]string{tc.host: srv.URL}, srv.Client())
			spec := Spec{Host: tc.host, Path: tc.path, Range: "^1.0.0"}
			repoURL := src.RepoURL(spec)

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			tags, err := src.Tags(ctx, repoURL)
			require.NoError(t, err)
			assert.Equal(t, TagRef{RefSHA: v100Commit, CommitSHA: v100Commit}, tags["v1.0.0"])
			assert.Equal(t, TagRef{RefSHA: v110TagObj, CommitSHA: v110Commit}, tags["v1.1.0"])
			assert.NotEqual(t, v110TagObj, v110Commit)

			tag, ref, version, err := spec.Pick(tags, "")
			require.NoError(t, err)
			assert.Equal(t, "v1.1.0", tag)
			assert.Equal(t, "1.1.0", version)

			pack, err := src.FetchPack(ctx, repoURL, ref.RefSHA)
			require.NoError(t, err)

			sum, manifest, err := Hash(pack, ref.RefSHA, ref.CommitSHA, "")
			require.NoError(t, err)
			assert.Contains(t, string(manifest), `"version":"1.1.0"`)

			outDir := filepath.Join(t.TempDir(), "unpacked")
			unpackedSum, err := Unpack(pack, ref.RefSHA, ref.CommitSHA, "", outDir)
			require.NoError(t, err)
			assert.Equal(t, sum, unpackedSum)

			dirSum, err := dirhash.HashDir(outDir, "", dirhash.Hash1)
			require.NoError(t, err)
			assert.Equal(t, dirSum, unpackedSum)

			gotIndex, err := os.ReadFile(filepath.Join(outDir, "src", "index.ts"))
			require.NoError(t, err)
			assert.Equal(t, baseText+"export const ver = '1.1.0';\n", string(gotIndex))

			// Also verify lightweight tag fetch works with depth=1.
			lightPack, err := src.FetchPack(ctx, repoURL, v100Commit)
			require.NoError(t, err)
			_, lightManifest, err := Hash(lightPack, v100Commit, v100Commit, "")
			require.NoError(t, err)
			assert.Contains(t, string(lightManifest), `"version":"1.0.0"`)
		})
	}
}

func TestSource_RealGit_SkipsSymlinksAndSubmodules(t *testing.T) {
	root := t.TempDir()
	var commitSHA string
	createBareGitRepo(t, root, "acme/specials", func(workDir string, git func(string, ...string) string) {
		writeTestFile(t, filepath.Join(workDir, "package.json"),
			`{"name":"github.com/acme/specials","type":"module","exports":"./src/index.ts"}`)
		writeTestFile(t, filepath.Join(workDir, "src/index.ts"), "export const ok = true;\n")
		git(workDir, "add", "-A")
		git(workDir, "commit", "-m", "base")
		baseCommit := git(workDir, "rev-parse", "HEAD")

		linkTarget := filepath.Join(workDir, ".link-target")
		writeTestFile(t, linkTarget, "package.json")
		blobSHA := git(workDir, "hash-object", "-w", linkTarget)
		require.NoError(t, os.Remove(linkTarget))

		git(workDir, "update-index", "--add", "--cacheinfo", "120000,"+blobSHA+",link.txt")
		git(workDir, "update-index", "--add", "--cacheinfo", "160000,"+baseCommit+",submod")
		git(workDir, "commit", "-m", "add symlink and submodule")
		git(workDir, "tag", "v1.0.0")
		commitSHA = git(workDir, "rev-parse", "HEAD")
	})

	srv := startGitHTTPServer(t, root)
	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	repoURL := src.RepoURL(Spec{Host: "github.com", Path: "acme/specials"})

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	pack, err := src.FetchPack(ctx, repoURL, commitSHA)
	require.NoError(t, err)

	outDir := filepath.Join(t.TempDir(), "unpacked")
	_, err = Unpack(pack, commitSHA, commitSHA, "", outDir)
	require.NoError(t, err)

	_, err = os.Stat(filepath.Join(outDir, "src", "index.ts"))
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(outDir, "link.txt"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = os.Stat(filepath.Join(outDir, "submod"))
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestSource_RealGit_Redirect(t *testing.T) {
	root := t.TempDir()
	var commitSHA string
	createBareGitRepo(t, root, "new/greet", func(workDir string, git func(string, ...string) string) {
		writeTestFile(t, filepath.Join(workDir, "package.json"),
			`{"name":"github.com/new/greet","version":"1.0.0","type":"module","exports":"./src/index.ts"}`)
		writeTestFile(t, filepath.Join(workDir, "src/index.ts"), "export const moved = true;\n")
		git(workDir, "add", "-A")
		git(workDir, "commit", "-m", "v1.0.0")
		git(workDir, "tag", "v1.0.0")
		commitSHA = git(workDir, "rev-parse", "HEAD")
	})

	backend := startGitHTTPServer(t, root)
	tests := map[string]struct {
		status int
	}{
		"301 Moved Permanently":  {status: http.StatusMovedPermanently},
		"302 Found":              {status: http.StatusFound},
		"308 Permanent Redirect": {status: http.StatusPermanentRedirect},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			redirSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if rest, ok := strings.CutPrefix(r.URL.Path, "/old/greet.git"); ok {
					target := backend.URL + "/new/greet.git" + rest
					if r.URL.RawQuery != "" {
						target += "?" + r.URL.RawQuery
					}
					http.Redirect(w, r, target, tc.status)
					return
				}
				http.NotFound(w, r)
			}))
			defer redirSrv.Close()

			src := NewSource(map[string]string{"github.com": redirSrv.URL}, redirSrv.Client())
			repoURL := src.RepoURL(Spec{Host: "github.com", Path: "old/greet"})

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			tags, err := src.Tags(ctx, repoURL)
			require.NoError(t, err)
			assert.Equal(t, commitSHA, tags["v1.0.0"].CommitSHA)

			pack, err := src.FetchPack(ctx, repoURL, commitSHA)
			require.NoError(t, err)
			_, manifest, err := Hash(pack, commitSHA, commitSHA, "")
			require.NoError(t, err)
			assert.Contains(t, string(manifest), `"name":"github.com/new/greet"`)
		})
	}
}

func TestSource_RedirectSecurity(t *testing.T) {
	t.Run("strips Authorization cross-host", func(t *testing.T) {
		var seenAuth string
		dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seenAuth = r.Header.Get("Authorization")
			_, err := w.Write([]byte("ok"))
			assert.NoError(t, err)
		}))
		defer dst.Close()

		srcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, dst.URL+"/final", http.StatusFound)
		}))
		defer srcSrv.Close()

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		src := NewSource(nil, srcSrv.Client())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srcSrv.URL+"/start", nil)
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer secret-token")

		body, err := src.do(req)
		require.NoError(t, err)
		assert.Equal(t, "ok", string(body))
		assert.Empty(t, seenAuth)
	})

	t.Run("rejects non-HTTP redirect scheme", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", "file:///etc/passwd")
			w.WriteHeader(http.StatusFound)
		}))
		defer srv.Close()

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		src := NewSource(nil, srv.Client())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/start", nil)
		require.NoError(t, err)

		_, err = src.do(req)
		require.Error(t, err)
		assert.ErrorContains(t, err, "unsupported redirect scheme")
	})

	t.Run("stops redirect loops", func(t *testing.T) {
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, srv.URL+"/loop", http.StatusFound)
		}))
		defer srv.Close()

		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()

		src := NewSource(nil, srv.Client())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/loop", nil)
		require.NoError(t, err)

		_, err = src.do(req)
		require.Error(t, err)
		assert.ErrorContains(t, err, "too many redirects")
	})
}

func TestSource_RealGit_MonorepoSubdir(t *testing.T) {
	tests := map[string]struct {
		host     string
		repoPath string
	}{
		"github monorepo": {
			host:     "github.com",
			repoPath: "acme/mono",
		},
		"nested gitlab monorepo": {
			host:     "gitlab.com",
			repoPath: "org/team/mono",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			uiName := tc.host + "/" + tc.repoPath + "/packages/ui"
			utilName := tc.host + "/" + tc.repoPath + "/packages/util"

			var uiCommit, uiTagObj string
			createBareGitRepo(t, root, tc.repoPath, func(workDir string, git func(string, ...string) string) {
				writeTestFile(t, filepath.Join(workDir, "README.md"), "# mono\n")
				writeTestFile(t, filepath.Join(workDir, "packages/ui/package.json"),
					`{"name":"`+uiName+`","version":"1.0.0","type":"module","exports":"./src/index.ts"}`)
				writeTestFile(t, filepath.Join(workDir, "packages/ui/src/index.ts"), "export const ui = '1.0.0';\n")
				writeTestFile(t, filepath.Join(workDir, "packages/util/package.json"),
					`{"name":"`+utilName+`","version":"2.0.0","type":"module","exports":"./src/index.ts"}`)
				writeTestFile(t, filepath.Join(workDir, "packages/util/src/index.ts"), "export const util = '2.0.0';\n")
				git(workDir, "add", "-A")
				git(workDir, "commit", "-m", "initial")
				git(workDir, "tag", "packages/ui/v1.0.0")
				git(workDir, "tag", "packages/util/v2.0.0")
				git(workDir, "tag", "v9.0.0")

				writeTestFile(t, filepath.Join(workDir, "packages/ui/package.json"),
					`{"name":"`+uiName+`","version":"1.1.0","type":"module","exports":"./src/index.ts"}`)
				writeTestFile(t, filepath.Join(workDir, "packages/ui/src/index.ts"), "export const ui = '1.1.0';\n")
				git(workDir, "add", "-A")
				git(workDir, "commit", "-m", "ui v1.1.0")
				git(workDir, "tag", "-a", "packages/ui/v1.1.0", "-m", "ui 1.1.0")
				uiCommit = git(workDir, "rev-parse", "HEAD")
				uiTagObj = git(workDir, "rev-parse", "refs/tags/packages/ui/v1.1.0")
			})

			srv := startGitHTTPServer(t, root)
			src := NewSource(map[string]string{tc.host: srv.URL}, srv.Client())
			cache := map[string]map[string]TagRef{}

			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()

			uiSpec, err := ParseSpec(uiName, "git:^1.0.0")
			require.NoError(t, err)
			repoURL, subdir, tags, err := src.Discover(ctx, uiSpec, cache)
			require.NoError(t, err)
			assert.Equal(t, "packages/ui", subdir)
			assert.Equal(t, TagRef{RefSHA: uiTagObj, CommitSHA: uiCommit}, tags["packages/ui/v1.1.0"])

			tag, ref, version, err := uiSpec.Pick(tags, subdir)
			require.NoError(t, err)
			assert.Equal(t, "packages/ui/v1.1.0", tag)
			assert.Equal(t, "1.1.0", version)

			pack, err := src.FetchPack(ctx, repoURL, ref.RefSHA)
			require.NoError(t, err)
			sum, manifest, err := Hash(pack, ref.RefSHA, ref.CommitSHA, subdir)
			require.NoError(t, err)
			assert.Contains(t, string(manifest), uiName)

			outDir := filepath.Join(t.TempDir(), "ui")
			unpackedSum, err := Unpack(pack, ref.RefSHA, ref.CommitSHA, subdir, outDir)
			require.NoError(t, err)
			assert.Equal(t, sum, unpackedSum)

			dirSum, err := dirhash.HashDir(outDir, "", dirhash.Hash1)
			require.NoError(t, err)
			assert.Equal(t, dirSum, unpackedSum)

			_, err = os.Stat(filepath.Join(outDir, "README.md"))
			assert.ErrorIs(t, err, os.ErrNotExist)
			_, err = os.Stat(filepath.Join(outDir, "packages"))
			assert.ErrorIs(t, err, os.ErrNotExist)

			// Sibling package reuses the cached tag map without listing the tags again.
			utilSpec, err := ParseSpec(utilName, "git:^2.0.0")
			require.NoError(t, err)
			utilURL, utilSubdir, utilTags, err := src.Discover(ctx, utilSpec, cache)
			require.NoError(t, err)
			assert.Equal(t, repoURL, utilURL)
			assert.Equal(t, "packages/util", utilSubdir)
			utilTag, _, utilVer, err := utilSpec.Pick(utilTags, utilSubdir)
			require.NoError(t, err)
			assert.Equal(t, "packages/util/v2.0.0", utilTag)
			assert.Equal(t, "2.0.0", utilVer)
		})
	}
}

func TestSource_Discover_Errors(t *testing.T) {
	sha := strings.Repeat("a", 40)
	validRefs := pkt("# service=git-upload-pack\n") + "0000" + pkt(sha+" refs/tags/packages/ui/v1.0.0\n") + "0000"

	tests := map[string]struct {
		handler    func(hits *[]string) http.HandlerFunc
		wantSub    string
		wantProbes int
		wantErr    string
	}{
		"404 on all prefixes returns longest-path error": {
			handler: func(hits *[]string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					*hits = append(*hits, r.URL.Path)
					http.NotFound(w, r)
				}
			},
			wantProbes: 4,
			wantErr:    "/acme/mono/packages/ui.git/info/refs",
		},
		"HTML 200 falls through to parent repo": {
			handler: func(hits *[]string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					*hits = append(*hits, r.URL.Path)
					if r.URL.Path == "/acme/mono.git/info/refs" {
						_, err := w.Write([]byte(validRefs))
						assert.NoError(t, err)
						return
					}
					_, err := w.Write([]byte("<!doctype html><html></html>"))
					assert.NoError(t, err)
				}
			},
			wantSub:    "packages/ui",
			wantProbes: 3,
		},
		"500 fails fast without probing parent": {
			handler: func(hits *[]string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					*hits = append(*hits, r.URL.Path)
					http.Error(w, "boom", http.StatusInternalServerError)
				}
			},
			wantProbes: 1,
			wantErr:    "500 Internal Server Error",
		},
		"429 fails fast without probing parent": {
			handler: func(hits *[]string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					*hits = append(*hits, r.URL.Path)
					http.Error(w, "slow down", http.StatusTooManyRequests)
				}
			},
			wantProbes: 1,
			wantErr:    "429 Too Many Requests",
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var hits []string
			srv := httptest.NewServer(tc.handler(&hits))
			defer srv.Close()

			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()

			src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
			spec, err := ParseSpec("github.com/acme/mono/packages/ui", "git:^1.0.0")
			require.NoError(t, err)

			_, sub, _, err := src.Discover(ctx, spec, nil)
			assert.Len(t, hits, tc.wantProbes)
			if tc.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantSub, sub)
		})
	}
}
