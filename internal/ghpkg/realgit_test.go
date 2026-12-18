package ghpkg

import (
	"context"
	"fmt"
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

func newGitHTTPHandler(tb testing.TB, projectRoot string) http.Handler {
	tb.Helper()
	gitBin, err := exec.LookPath("git")
	if err != nil {
		tb.Skip("git binary not found in PATH")
	}
	return &cgi.Handler{
		Path: gitBin,
		Args: []string{"http-backend"},
		Env: []string{
			"GIT_PROJECT_ROOT=" + projectRoot,
			"GIT_HTTP_EXPORT_ALL=1",
		},
		InheritEnv: []string{"PATH", "SystemRoot", "COMSPEC", "TEMP", "TMP", "HOME", "USERPROFILE"},
	}
}

func startGitHTTPServer(tb testing.TB, projectRoot string) *httptest.Server {
	tb.Helper()
	srv := httptest.NewServer(newGitHTTPHandler(tb, projectRoot))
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

			sum, manifest, _, err := Hash(pack, ref.RefSHA, ref.CommitSHA, "")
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
			_, lightManifest, _, err := Hash(lightPack, v100Commit, v100Commit, "")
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
			_, manifest, _, err := Hash(pack, commitSHA, commitSHA, "")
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
			sum, manifest, _, err := Hash(pack, ref.RefSHA, ref.CommitSHA, subdir)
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
		"401 on missing paths falls through to parent repo": {
			// GitHub and GitLab answer 401, not 404, for a path that is no repository.
			handler: func(hits *[]string) http.HandlerFunc {
				return func(w http.ResponseWriter, r *http.Request) {
					*hits = append(*hits, r.URL.Path)
					if r.URL.Path == "/acme/mono.git/info/refs" {
						_, err := w.Write([]byte(validRefs))
						assert.NoError(t, err)
						return
					}
					w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
					http.Error(w, "unauthorized", http.StatusUnauthorized)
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
			src.git = "" // exercise HTTP only; git fallback is tested separately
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

func TestSource_RealGit_FallbackAuth(t *testing.T) {
	root := t.TempDir()
	const pkgName = "github.com/acme/mono/packages/ui"
	createBareGitRepo(t, root, "acme/mono", func(workDir string, git func(string, ...string) string) {
		writeTestFile(t, filepath.Join(workDir, "package.json"),
			`{"name":"github.com/acme/mono","type":"module"}`)
		writeTestFile(t, filepath.Join(workDir, "packages/ui/package.json"),
			`{"name":"`+pkgName+`","version":"1.0.0","type":"module","exports":"./src/index.ts"}`)
		writeTestFile(t, filepath.Join(workDir, "packages/ui/src/index.ts"), "export const ui = '1.0.0';\n")
		git(workDir, "add", "-A")
		git(workDir, "commit", "-m", "v1.0.0")
		git(workDir, "tag", "-a", "packages/ui/v1.0.0", "-m", "release v1.0.0")
	})

	handler := newGitHTTPHandler(t, root)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "user" || pass != "secret" {
			// The longest path answers with a web page, so only a shorter
			// probe's 401 shows that git may reach the repository.
			if strings.HasPrefix(r.URL.Path, "/acme/mono/packages/ui.git/") {
				_, err := w.Write([]byte("<!doctype html><html></html>"))
				assert.NoError(t, err)
				return
			}
			w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	cfg := filepath.Join(t.TempDir(), "gitconfig")
	require.NoError(t, os.WriteFile(cfg, []byte(fmt.Sprintf(
		"[url \"http://user:secret@%s/\"]\n\tinsteadOf = %s/\n",
		strings.TrimPrefix(srv.URL, "http://"), srv.URL)), 0o644))
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "not-a-repo"))

	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	require.NotEmpty(t, src.git, "git must be installed for this test")

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	spec, err := ParseSpec(pkgName, "git:^1.0.0")
	require.NoError(t, err)

	repoURL, subdir, tags, err := src.Discover(ctx, spec, nil)
	require.NoError(t, err)
	assert.Equal(t, srv.URL+"/acme/mono.git", repoURL)
	assert.Equal(t, "packages/ui", subdir)
	assert.Contains(t, tags, "packages/ui/v1.0.0")

	tag, ref, version, err := spec.Pick(tags, subdir)
	require.NoError(t, err)
	assert.Equal(t, "packages/ui/v1.0.0", tag)
	assert.Equal(t, "1.0.0", version)
	assert.NotEqual(t, ref.RefSHA, ref.CommitSHA, "annotated tag should peel")

	pack, err := src.FetchPack(ctx, repoURL, ref.RefSHA)
	require.NoError(t, err)
	sum, manifest, _, err := Hash(pack, ref.RefSHA, ref.CommitSHA, subdir)
	require.NoError(t, err)
	assert.Contains(t, string(manifest), pkgName)

	outDir := filepath.Join(t.TempDir(), "ui")
	unpacked, err := Unpack(pack, ref.RefSHA, ref.CommitSHA, subdir, outDir)
	require.NoError(t, err)
	assert.Equal(t, sum, unpacked)
	got, err := os.ReadFile(filepath.Join(outDir, "src", "index.ts"))
	require.NoError(t, err)
	assert.Equal(t, "export const ui = '1.0.0';\n", string(got))
}

func TestSource_RealGit_Fallback404InsteadOf(t *testing.T) {
	root := t.TempDir()
	createBareGitRepo(t, root, "acme/greet", func(workDir string, git func(string, ...string) string) {
		writeTestFile(t, filepath.Join(workDir, "package.json"),
			`{"name":"github.com/acme/greet","version":"1.0.0","type":"module","exports":"./src/index.ts"}`)
		writeTestFile(t, filepath.Join(workDir, "src/index.ts"), "export const greet = 'hi';\n")
		git(workDir, "add", "-A")
		git(workDir, "commit", "-m", "v1.0.0")
		git(workDir, "tag", "v1.0.0")
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	fileRoot := filepath.ToSlash(root)
	if !strings.HasPrefix(fileRoot, "/") {
		fileRoot = "/" + fileRoot
	}
	cfg := filepath.Join(t.TempDir(), "gitconfig")
	require.NoError(t, os.WriteFile(cfg, []byte(fmt.Sprintf(
		"[url \"file://%s/\"]\n\tinsteadOf = %s/\n", fileRoot, srv.URL)), 0o644))
	// A sha256 default must not reach the temporary repository the fallback
	// fetches into.
	t.Setenv("GIT_DEFAULT_HASH", "sha256")
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")

	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	require.NotEmpty(t, src.git, "git must be installed for this test")

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	spec, err := ParseSpec("github.com/acme/greet", "git:^1.0.0")
	require.NoError(t, err)

	repoURL, subdir, tags, err := src.Discover(ctx, spec, nil)
	require.NoError(t, err)
	assert.Equal(t, srv.URL+"/acme/greet.git", repoURL)
	assert.Empty(t, subdir)
	assert.Contains(t, tags, "v1.0.0")

	tag, ref, version, err := spec.Pick(tags, subdir)
	require.NoError(t, err)
	assert.Equal(t, "v1.0.0", tag)
	assert.Equal(t, "1.0.0", version)

	pack, err := src.FetchPack(ctx, repoURL, ref.RefSHA)
	require.NoError(t, err)
	_, manifest, _, err := Hash(pack, ref.RefSHA, ref.CommitSHA, subdir)
	require.NoError(t, err)
	assert.Contains(t, string(manifest), "github.com/acme/greet")
}

func TestSource_RealGit_FallbackFailsFastWithoutCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	cfg := filepath.Join(t.TempDir(), "gitconfig")
	require.NoError(t, os.WriteFile(cfg, nil, 0o644))
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	// An askpass, such as an editor's sign-in prompt, must not be asked.
	asked := filepath.Join(t.TempDir(), "asked")
	askpass := filepath.Join(t.TempDir(), "askpass.sh")
	require.NoError(t, os.WriteFile(askpass,
		[]byte("#!/bin/sh\ntouch '"+filepath.ToSlash(asked)+"'\necho secret\n"), 0o755))
	t.Setenv("GIT_ASKPASS", askpass)
	t.Setenv("SSH_ASKPASS", askpass)

	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	require.NotEmpty(t, src.git, "git must be installed for this test")

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	spec, err := ParseSpec("github.com/acme/greet", "git:^1.0.0")
	require.NoError(t, err)

	_, _, _, err = src.Discover(ctx, spec, nil)

	require.Error(t, err)
	assert.ErrorContains(t, err, "401")
	assert.ErrorContains(t, err, "git fallback")
	assert.NoFileExists(t, asked)
}

func TestHash_Made_RealGit(t *testing.T) {
	root := t.TempDir()
	createBareGitRepo(t, root, "acme/greet", func(workDir string, git func(string, ...string) string) {
		writeTestFile(t, filepath.Join(workDir, "package.json"), `{"name":"github.com/acme/greet"}`)
		git(workDir, "add", "-A")
		t.Setenv("GIT_COMMITTER_DATE", "2020-01-02T03:04:05Z")
		git(workDir, "commit", "-m", "v1.0.0")
		git(workDir, "tag", "v1.0.0")
		// The tagger's date, not the commit's, dates an annotated tag.
		t.Setenv("GIT_COMMITTER_DATE", "2024-05-06T07:08:09Z")
		git(workDir, "tag", "-a", "v1.1.0", "-m", "v1.1.0")
	})
	srv := startGitHTTPServer(t, root)
	src := NewSource(map[string]string{"github.com": srv.URL}, srv.Client())
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	repoURL := srv.URL + "/acme/greet.git"
	tags, err := src.Tags(ctx, repoURL)
	require.NoError(t, err)

	tests := map[string]struct {
		tag  string
		want time.Time
	}{
		"lightweight tag: committer date": {tag: "v1.0.0", want: time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)},
		"annotated tag: tagger date":      {tag: "v1.1.0", want: time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ref := tags[tt.tag]
			pack, err := src.FetchPack(ctx, repoURL, ref.RefSHA)
			require.NoError(t, err)

			_, _, got, err := Hash(pack, ref.RefSHA, ref.CommitSHA, "")

			require.NoError(t, err)
			assert.True(t, tt.want.Equal(got), "got %s", got)
		})
	}
}
