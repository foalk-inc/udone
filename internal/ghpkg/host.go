package ghpkg

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// TagRef is the git advertisement for one tag: RefSHA is the advertised
// refs/tags/<tag> object (a tag object for an annotated tag), and CommitSHA
// is the commit it peels to (equal to RefSHA for a lightweight tag).
type TagRef struct {
	RefSHA    string
	CommitSHA string
}

// Source fetches tag advertisements and shallow packfiles over git smart HTTP,
// falling back to the user's git for private repositories that need its
// credential helpers, SSH keys or URL rewrites.
type Source struct {
	hosts map[string]string // optional host -> base URL overrides for tests
	http  *http.Client
	netrc []netrcEntry
	git   string // git executable for fallback; "" disables it

	gitEnvOnce sync.Once
	gitEnv     []string // environment for git, set on its first run
}

// NewSource returns a source that fetches over HTTP(S). hosts may override
// specific hostnames with test server URLs; client defaults to a 2-minute
// timeout when nil.
func NewSource(hosts map[string]string, client *http.Client) *Source {
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Minute}
	}
	gitPath, err := exec.LookPath("git")
	if err != nil {
		gitPath = ""
	}
	return &Source{hosts: hosts, http: client, git: gitPath}
}

// RepoURL is spec's repository's git URL.
func (s *Source) RepoURL(spec Spec) string {
	if base, ok := s.hosts[spec.Host]; ok {
		return strings.TrimSuffix(base, "/") + "/" + spec.Path + ".git"
	}
	return "https://" + spec.Host + "/" + spec.Path + ".git"
}

// Tags lists the tags of the repository at gitURL with their ref and commit
// SHAs, as git ls-remote --tags does: from git's smart HTTP advertisement,
// which every git host serves with no API and no token for a public repo.
func (s *Source) Tags(ctx context.Context, gitURL string) (map[string]TagRef, error) {
	url := strings.TrimSuffix(gitURL, "/") + "/info/refs?service=git-upload-pack"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	s.authorize(req)
	body, err := s.do(req)
	if err != nil {
		return nil, err
	}
	return parseRefs(body)
}

// FetchPack fetches a shallow (depth=1) packfile for wantSHA from gitURL via
// git smart HTTP. If the host rejects the request with 401, 403 or 404, it
// tries the user's git with the same repository URL and tag object.
func (s *Source) FetchPack(ctx context.Context, gitURL, wantSHA string) ([]byte, error) {
	pack, err := s.fetchPackHTTP(ctx, gitURL, wantSHA)
	if err == nil {
		return pack, nil
	}
	if s.git == "" || !isFallbackEligible(err) {
		return nil, err
	}
	fallback, gitErr := s.fetchPackGit(ctx, gitURL, wantSHA)
	if gitErr != nil {
		return nil, errors.Join(err, fmt.Errorf("git fallback: %w", gitErr))
	}
	return fallback, nil
}

func (s *Source) fetchPackHTTP(ctx context.Context, gitURL, wantSHA string) ([]byte, error) {
	var reqBody bytes.Buffer
	writePktLine(&reqBody, "want "+wantSHA+" side-band-64k ofs-delta\n")
	writePktLine(&reqBody, "deepen 1\n")
	reqBody.WriteString("0000")
	writePktLine(&reqBody, "done\n")

	url := strings.TrimSuffix(gitURL, "/") + "/git-upload-pack"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody.Bytes()))
	if err != nil {
		return nil, err
	}
	s.authorize(req)
	req.Header.Set("Content-Type", "application/x-git-upload-pack-request")
	req.Header.Set("Accept", "application/x-git-upload-pack-result")

	raw, err := s.do(req)
	if err != nil {
		return nil, err
	}
	return demuxSideband(raw)
}

const (
	maxRedirects  = 10
	maxRepoProbes = 8
)

var errNotGitAdvertisement = errors.New("not a git advertisement")

type httpStatusError struct {
	method     string
	url        string
	statusCode int
	status     string
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("%s %s: %s", e.method, e.url, e.status)
}

func isProbeMiss(err error) bool {
	var exitErr *exec.ExitError
	if errors.Is(err, errNotGitAdvertisement) || errors.As(err, &exitErr) {
		// A git that exits with an error could not list this path's tags.
		return true
	}
	var statusErr *httpStatusError
	// A 4xx (not found, or a private repo the host hides) means this path is
	// not a repository to probe further; a timeout or rate limit is not.
	return errors.As(err, &statusErr) && statusErr.statusCode >= 400 && statusErr.statusCode < 500 &&
		statusErr.statusCode != http.StatusRequestTimeout && statusErr.statusCode != http.StatusTooManyRequests
}

// Discover finds the git repository root for spec (probing from longest path
// down to <host>/<first-segment> when a package lives in a monorepo
// subdirectory), returning its repository URL, relative subdirectory ("" for
// a root package), and tag map. cache, when non-nil, is updated with each tag
// map found, keyed by repository URL. When no path answers over HTTP and one
// was refused with 401, 403 or 404, the same paths are tried with the user's
// git, whose credentials may reach a private repository.
func (s *Source) Discover(ctx context.Context, spec Spec, cache map[string]map[string]TagRef) (repoURL, subdir string, tags map[string]TagRef, err error) {
	repoURL, subdir, tags, refused, err := s.discover(ctx, spec, cache, s.Tags)
	if err == nil || !refused || s.git == "" || ctx.Err() != nil {
		return repoURL, subdir, tags, err
	}
	repoURL, subdir, tags, _, gitErr := s.discover(ctx, spec, cache, s.tagsGit)
	if gitErr != nil {
		return "", "", nil, errors.Join(err, fmt.Errorf("git fallback: %w", gitErr))
	}
	return repoURL, subdir, tags, nil
}

// discover probes spec's path prefixes with tagsOf, longest first. When every
// probe misses, its error is the first probe's, and refused reports whether
// any was answered with 401, 403 or 404.
func (s *Source) discover(ctx context.Context, spec Spec, cache map[string]map[string]TagRef,
	tagsOf func(context.Context, string) (map[string]TagRef, error),
) (repoURL, subdir string, tags map[string]TagRef, refused bool, err error) {
	parts := strings.Split(spec.Path, "/")
	var firstErr error
	probes := 0
	for i := len(parts); i >= 1 && probes < maxRepoProbes; i-- {
		probes++
		repoPath := strings.Join(parts[:i], "/")
		sub := strings.Join(parts[i:], "/")
		url := s.RepoURL(Spec{Host: spec.Host, Path: repoPath})
		if cache != nil && cache[url] != nil {
			return url, sub, cache[url], false, nil
		}
		got, err := tagsOf(ctx, url)
		if err == nil {
			if cache != nil {
				cache[url] = got
			}
			return url, sub, got, false, nil
		}
		if firstErr == nil {
			firstErr = err
		}
		if ctx.Err() != nil || !isProbeMiss(err) {
			return "", "", nil, false, err
		}
		refused = refused || isFallbackEligible(err)
	}
	return "", "", nil, refused, firstErr
}

func (s *Source) do(req *http.Request) ([]byte, error) {
	client := *s.http
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	cur := req
	for redirects := 0; ; redirects++ {
		res, err := client.Do(cur)
		if err != nil {
			return nil, fmt.Errorf("%s %s: %w", cur.Method, cur.URL, err)
		}
		if isRedirectStatus(res.StatusCode) {
			loc := res.Header.Get("Location")
			if loc != "" {
				_, drainErr := io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
				if closeErr := errors.Join(drainErr, res.Body.Close()); closeErr != nil {
					return nil, fmt.Errorf("%s %s: %w", cur.Method, cur.URL, closeErr)
				}
				if redirects >= maxRedirects {
					return nil, fmt.Errorf("%s %s: too many redirects", cur.Method, cur.URL)
				}
				target, err := cur.URL.Parse(loc)
				if err != nil {
					return nil, fmt.Errorf("%s %s: redirect %q: %w", cur.Method, cur.URL, loc, err)
				}
				if target.Scheme != "http" && target.Scheme != "https" {
					return nil, fmt.Errorf("%s %s: unsupported redirect scheme %q", cur.Method, cur.URL, target.Scheme)
				}
				next := cur.Clone(cur.Context())
				next.URL = target
				next.Host = ""
				if cur.Body != nil {
					if cur.GetBody == nil {
						return nil, fmt.Errorf("%s %s: cannot replay request body on redirect", cur.Method, cur.URL)
					}
					bodyReader, err := cur.GetBody()
					if err != nil {
						return nil, fmt.Errorf("%s %s: %w", cur.Method, cur.URL, err)
					}
					next.Body = bodyReader
				}
				if target.Scheme != cur.URL.Scheme || !strings.EqualFold(target.Host, cur.URL.Host) {
					next.Header.Del("Authorization")
				}
				cur = next
				continue
			}
		}
		if res.StatusCode != http.StatusOK {
			closeErr := res.Body.Close()
			return nil, errors.Join(&httpStatusError{
				method:     cur.Method,
				url:        cur.URL.String(),
				statusCode: res.StatusCode,
				status:     res.Status,
			}, closeErr)
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, maxPack+1))
		closeErr := res.Body.Close()
		if err = errors.Join(err, closeErr); err != nil {
			return nil, fmt.Errorf("%s %s: %w", cur.Method, cur.URL, err)
		}
		if len(body) > maxPack {
			return nil, fmt.Errorf("%s %s: more than %d bytes", cur.Method, cur.URL, maxPack)
		}
		return body, nil
	}
}

func isRedirectStatus(code int) bool {
	switch code {
	case http.StatusMovedPermanently, http.StatusFound,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

// parseRefs reads the advertisement of git-upload-pack, protocol version 0:
// pkt-lines of "<sha> <ref>", the first with capabilities after a NUL. An
// annotated tag is advertised twice, the second time peeled ("^{}") to its
// commit.
func parseRefs(body []byte) (map[string]TagRef, error) {
	tags := map[string]TagRef{}
	r := bufio.NewReader(bytes.NewReader(body))
	sawPkt := false
	for {
		line, flush, err := readPktLine(r)
		if errors.Is(err, io.EOF) {
			if !sawPkt {
				return nil, fmt.Errorf("info/refs: %w", errNotGitAdvertisement)
			}
			return dropPeeledOnly(tags), nil
		}
		if err != nil {
			return nil, fmt.Errorf("info/refs: %w", err)
		}
		if flush {
			continue
		}
		sawPkt = true
		text := strings.TrimSuffix(string(line), "\n")
		if strings.HasPrefix(text, "#") {
			continue // "# service=git-upload-pack"
		}
		text, _, _ = strings.Cut(text, "\x00")
		if sha, ref, ok := strings.Cut(text, " "); ok {
			addTagRef(tags, sha, ref)
		}
	}
}

// addTagRef records one line of a ref advertisement, sha and ref, in tags if
// ref is a tag: an annotated tag's peeled line, "<tag>^{}", gives its commit.
func addTagRef(tags map[string]TagRef, sha, ref string) {
	name, ok := strings.CutPrefix(ref, "refs/tags/")
	if !ok || !isObjectSHA(sha) {
		return
	}
	if base, peeled := strings.CutSuffix(name, "^{}"); peeled {
		tr := tags[base]
		tr.CommitSHA = sha
		tags[base] = tr
		return
	}
	tr := tags[name]
	tr.RefSHA = sha
	if tr.CommitSHA == "" {
		tr.CommitSHA = sha
	}
	tags[name] = tr
}

// dropPeeledOnly removes the tags that had a peeled line and no line of their
// own, which name no object to fetch.
func dropPeeledOnly(tags map[string]TagRef) map[string]TagRef {
	maps.DeleteFunc(tags, func(_ string, tr TagRef) bool { return tr.RefSHA == "" })
	return tags
}

// isObjectSHA reports whether s is a SHA-1 object name in lowercase hex.
func isObjectSHA(s string) bool {
	if len(s) != 40 {
		return false
	}
	return !strings.ContainsFunc(s, func(c rune) bool {
		return (c < '0' || c > '9') && (c < 'a' || c > 'f')
	})
}

func demuxSideband(raw []byte) ([]byte, error) {
	if bytes.HasPrefix(raw, []byte("PACK")) {
		return raw, nil
	}
	r := bytes.NewReader(raw)
	var pack bytes.Buffer
	inPack := false
	for {
		line, flush, err := readPktLine(r)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("upload-pack response: %w", err)
		}
		if flush {
			continue
		}
		if !inPack {
			if len(line) > 0 && (line[0] == 1 || line[0] == 2 || line[0] == 3) {
				inPack = true
			} else {
				s := strings.TrimSuffix(string(line), "\n")
				if msg, ok := strings.CutPrefix(s, "ERR "); ok {
					return nil, fmt.Errorf("remote error: %s", msg)
				}
				if s == "NAK" || strings.HasPrefix(s, "shallow ") || strings.HasPrefix(s, "ACK ") {
					continue
				}
				return nil, fmt.Errorf("upload-pack response: unexpected line %q", s)
			}
		}
		if len(line) == 0 {
			continue
		}
		switch line[0] {
		case 1:
			pack.Write(line[1:])
		case 2:
			// Progress message; ignore.
		case 3:
			return nil, fmt.Errorf("remote error: %s", strings.TrimSpace(string(line[1:])))
		default:
			return nil, fmt.Errorf("unexpected sideband channel %d", line[0])
		}
	}
	if pack.Len() == 0 {
		return nil, errors.New("upload-pack response: empty packfile")
	}
	return pack.Bytes(), nil
}

func readPktLine(r io.Reader) (payload []byte, flush bool, err error) {
	var head [4]byte
	if _, err := io.ReadFull(r, head[:]); err != nil {
		return nil, false, err
	}
	n, err := strconv.ParseUint(string(head[:]), 16, 16)
	if err != nil {
		return nil, false, errNotGitAdvertisement
	}
	if n == 0 || n == 1 || n == 2 {
		return nil, true, nil
	}
	if n < 4 {
		return nil, false, fmt.Errorf("bad pkt-line length %d", n)
	}
	buf := make([]byte, n-4)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, false, err
	}
	return buf, false, nil
}

func writePktLine(w *bytes.Buffer, s string) {
	fmt.Fprintf(w, "%04x%s", len(s)+4, s)
}
