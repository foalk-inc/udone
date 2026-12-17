package ghpkg

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// host is where a shorthand such as "github:" points. Listing the tags is
// git's and the same everywhere; only the archive of a commit is the host's.
type host interface {
	// Repo is the repository's git URL, which info/refs is below.
	Repo(owner, repo string) string
	// Archive is the URL of a gzipped tar of the files at commit.
	Archive(owner, repo, commit string) string
}

var _ host = GitHub{}

// GitHub is github.com, or what its fields point at instead, in tests.
type GitHub struct {
	GitBase     string // https://github.com
	ArchiveBase string // https://codeload.github.com
}

// DefaultGitHub is the real one.
var DefaultGitHub = GitHub{GitBase: "https://github.com", ArchiveBase: "https://codeload.github.com"}

// Repo returns the git URL of owner/repo.
func (g GitHub) Repo(owner, repo string) string {
	return strings.TrimSuffix(g.GitBase, "/") + "/" + owner + "/" + repo + ".git"
}

// Archive is by commit, not by tag: a tag can be moved, and GitHub names the
// archive's top directory after what the URL names, so the two URLs give
// different bytes for the same files.
func (g GitHub) Archive(owner, repo, commit string) string {
	return strings.TrimSuffix(g.ArchiveBase, "/") + "/" + owner + "/" + repo + "/tar.gz/" + commit
}

// isKnownHost reports whether name is a shorthand ParseSpec accepts.
func isKnownHost(name string) bool { return name == "github" }

// Source fetches from the hosts.
type Source struct {
	hosts map[string]host
	http  *http.Client
}

// NewSource returns a source that reaches github: through g.
func NewSource(g GitHub) *Source {
	return &Source{
		hosts: map[string]host{"github": g},
		http:  &http.Client{Timeout: 2 * time.Minute},
	}
}

func (s *Source) host(spec Spec) (host, error) {
	h, ok := s.hosts[spec.Host]
	if !ok {
		return nil, fmt.Errorf("%s: no host %q", spec, spec.Host)
	}
	return h, nil
}

// RepoURL is spec's repository's git URL.
func (s *Source) RepoURL(spec Spec) (string, error) {
	h, err := s.host(spec)
	if err != nil {
		return "", err
	}
	return h.Repo(spec.Owner, spec.Repo), nil
}

// ArchiveURL is the URL of the files of spec's repository at commit.
func (s *Source) ArchiveURL(spec Spec, commit string) (string, error) {
	h, err := s.host(spec)
	if err != nil {
		return "", err
	}
	return h.Archive(spec.Owner, spec.Repo, commit), nil
}

// Tags lists the tags of the repository at gitURL with their commits, as
// git ls-remote --tags does: from git's smart HTTP advertisement, which every
// git host serves, with no API and no token for a public repository.
func (s *Source) Tags(ctx context.Context, gitURL string) (map[string]string, error) {
	body, err := s.Get(ctx, gitURL+"/info/refs?service=git-upload-pack")
	if err != nil {
		return nil, err
	}
	return parseRefs(body)
}

// parseRefs reads the advertisement of git-upload-pack, protocol version 0:
// pkt-lines of "<sha> <ref>", the first with capabilities after a NUL. An
// annotated tag is advertised twice, the second time peeled ("^{}") to the
// commit, which is the one kept.
func parseRefs(body []byte) (map[string]string, error) {
	tags := map[string]string{}
	r := bufio.NewReader(bytes.NewReader(body))
	for {
		head := make([]byte, 4)
		if _, err := io.ReadFull(r, head); errors.Is(err, io.EOF) {
			return tags, nil
		} else if err != nil {
			return nil, fmt.Errorf("info/refs: %w", err)
		}
		n, err := strconv.ParseUint(string(head), 16, 16)
		if err != nil {
			return nil, fmt.Errorf("info/refs: not a git advertisement")
		}
		if n == 0 {
			continue // a flush, after the service line and at the end
		}
		if n < 4 {
			return nil, fmt.Errorf("info/refs: bad pkt-line length %d", n)
		}
		line := make([]byte, n-4)
		if _, err := io.ReadFull(r, line); err != nil {
			return nil, fmt.Errorf("info/refs: %w", err)
		}
		text := strings.TrimSuffix(string(line), "\n")
		if strings.HasPrefix(text, "#") {
			continue // "# service=git-upload-pack"
		}
		text, _, _ = strings.Cut(text, "\x00")
		sha, ref, ok := strings.Cut(text, " ")
		if !ok || len(sha) != 40 {
			continue
		}
		name, ok := strings.CutPrefix(ref, "refs/tags/")
		if !ok {
			continue
		}
		if base, peeled := strings.CutSuffix(name, "^{}"); peeled {
			tags[base] = sha
		} else if _, seen := tags[name]; !seen {
			tags[name] = sha
		}
	}
}

// Get returns url's body, following redirects.
func (s *Source) Get(ctx context.Context, url string) (body []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, res.Status)
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, maxArchive+1))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	if len(body) > maxArchive {
		return nil, fmt.Errorf("GET %s: more than %d bytes", url, maxArchive)
	}
	return body, nil
}
