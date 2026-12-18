package ghpkg

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	maxGitRefs   = 8 << 20
	maxGitStderr = 64 << 10
)

var errNoGit = errors.New("git not found")

// isFallbackEligible reports whether err is an HTTP response that may succeed
// through the user's git credentials or URL rewrites.
func isFallbackEligible(err error) bool {
	var statusErr *httpStatusError
	if !errors.As(err, &statusErr) {
		return false
	}
	switch statusErr.statusCode {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		return true
	default:
		return false
	}
}

// tagsGit lists tags through the user's git, for private repositories or
// remotes configured with insteadOf. Git runs in an empty directory so no
// repository-local config or hooks are read.
func (s *Source) tagsGit(ctx context.Context, gitURL string) (tags map[string]TagRef, err error) {
	if s.git == "" {
		return nil, errNoGit
	}
	dir, err := os.MkdirTemp("", "udone-git-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()

	if err := validateGitRepoURL(gitURL); err != nil {
		return nil, err
	}
	out, err := s.runGit(ctx, dir, maxGitRefs, "ls-remote", "--tags", "--", gitURL)
	if err != nil {
		return nil, err
	}
	return parseGitTags(out), nil
}

// parseGitTags reads `git ls-remote --tags` output into the same tag map
// parseRefs builds, with peeled annotated tags as CommitSHA.
func parseGitTags(out []byte) map[string]TagRef {
	tags := map[string]TagRef{}
	for line := range strings.SplitSeq(string(out), "\n") {
		line = strings.TrimSuffix(line, "\r")
		sha, ref, ok := strings.Cut(line, "\t")
		if !ok || len(sha) != 40 {
			continue
		}
		name, ok := strings.CutPrefix(ref, "refs/tags/")
		if !ok {
			continue
		}
		if base, peeled := strings.CutSuffix(name, "^{}"); peeled {
			tr := tags[base]
			tr.CommitSHA = sha
			tags[base] = tr
		} else {
			tr := tags[name]
			tr.RefSHA = sha
			if tr.CommitSHA == "" {
				tr.CommitSHA = sha
			}
			tags[name] = tr
		}
	}
	return tags
}

// fetchPackGit fetches a shallow packfile with the user's git and returns its
// bytes for the same Hash/Unpack verification as the HTTP path.
func (s *Source) fetchPackGit(ctx context.Context, gitURL, wantSHA string) (pack []byte, err error) {
	if s.git == "" {
		return nil, errNoGit
	}
	if err := validateGitRepoURL(gitURL); err != nil {
		return nil, err
	}
	if _, err := hex.DecodeString(wantSHA); err != nil || len(wantSHA) != 40 {
		return nil, fmt.Errorf("git: invalid object SHA %q", wantSHA)
	}
	dir, err := os.MkdirTemp("", "udone-git-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()

	empty := filepath.Join(dir, "empty")
	if err := os.Mkdir(empty, 0o700); err != nil {
		return nil, err
	}
	gitDir := filepath.Join(dir, "repo.git")
	if _, err := s.runGit(ctx, dir, maxGitRefs, "init", "--bare", "--quiet", "--template=", gitDir); err != nil {
		return nil, err
	}
	if _, err := s.runGit(ctx, dir, maxGitRefs,
		"-c", "core.hooksPath="+empty,
		"--git-dir="+gitDir,
		"fetch", "--quiet", "--depth=1", "--no-tags", "--no-recurse-submodules",
		"--", gitURL, wantSHA+":refs/udone/fetch"); err != nil {
		return nil, err
	}
	pack, err = s.runGit(ctx, dir, maxPack,
		"-c", "core.hooksPath="+empty,
		"--git-dir="+gitDir,
		"pack-objects", "--all", "--stdout")
	if err != nil {
		return nil, err
	}
	return pack, nil
}

func validateGitRepoURL(gitURL string) error {
	u, err := url.Parse(gitURL)
	if err != nil {
		return fmt.Errorf("git: repo URL: %w", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("git: unsupported repo URL %q", gitURL)
	}
	return nil
}

func (s *Source) runGit(ctx context.Context, dir string, maxOut int, args ...string) ([]byte, error) {
	stdout := &limitedBuffer{limit: maxOut}
	stderr := &limitedBuffer{limit: maxGitStderr}
	cmd := exec.CommandContext(ctx, s.git, args...)
	cmd.Dir = dir
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = gitEnv()
	if err := cmd.Run(); err != nil {
		if stdout.exceeded {
			return nil, fmt.Errorf("git %s: output exceeds %d bytes", args[0], maxOut)
		}
		if msg := strings.TrimSpace(stderr.buf.String()); msg != "" {
			return nil, fmt.Errorf("git %s: %s: %w", args[0], msg, err)
		}
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	if stdout.exceeded {
		return nil, fmt.Errorf("git %s: output exceeds %d bytes", args[0], maxOut)
	}
	return stdout.buf.Bytes(), nil
}

// gitEnv is the environment for git fallback commands: the user's config,
// credential helpers and SSH settings stay, but repository-local variables are
// cleared and nothing may prompt, as in cmd/go: a build must not wait on a
// password, a passphrase or a sign-in window.
func gitEnv() []string {
	env := os.Environ()
	out := make([]string, 0, len(env)+3)
	for _, item := range env {
		key, _, _ := strings.Cut(item, "=")
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_COMMON_DIR", "GIT_NAMESPACE",
			"GIT_TERMINAL_PROMPT":
			continue
		}
		out = append(out, item)
	}
	out = append(out, "GIT_TERMINAL_PROMPT=0")
	if os.Getenv("GIT_SSH") == "" && os.Getenv("GIT_SSH_COMMAND") == "" {
		out = append(out, "GIT_SSH_COMMAND=ssh -o ControlMaster=no -o BatchMode=yes")
	}
	if os.Getenv("GCM_INTERACTIVE") == "" {
		out = append(out, "GCM_INTERACTIVE=never")
	}
	return out
}

// limitedBuffer keeps at most limit bytes and records when more arrived.
type limitedBuffer struct {
	buf      bytes.Buffer
	limit    int
	exceeded bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > b.limit {
		b.exceeded = true
		if room := b.limit - b.buf.Len(); room > 0 {
			if _, err := b.buf.Write(p[:room]); err != nil {
				return 0, err
			}
		}
		return len(p), nil
	}
	return b.buf.Write(p)
}

var _ io.Writer = (*limitedBuffer)(nil)
