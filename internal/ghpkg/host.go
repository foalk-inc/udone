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

// TagRef is the git advertisement for one tag: RefSHA is the advertised
// refs/tags/<tag> object (a tag object for an annotated tag), and CommitSHA
// is the commit it peels to (equal to RefSHA for a lightweight tag).
type TagRef struct {
	RefSHA    string
	CommitSHA string
}

// Source fetches tag advertisements and shallow packfiles over git smart HTTP.
type Source struct {
	hosts map[string]string // optional host -> base URL overrides for tests
	http  *http.Client
}

// NewSource returns a source that fetches over HTTP(S). hosts may override
// specific hostnames with test server URLs; client defaults to a 2-minute
// timeout when nil.
func NewSource(hosts map[string]string, client *http.Client) *Source {
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Minute}
	}
	return &Source{hosts: hosts, http: client}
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
	body, err := s.get(ctx, strings.TrimSuffix(gitURL, "/")+"/info/refs?service=git-upload-pack")
	if err != nil {
		return nil, err
	}
	return parseRefs(body)
}

// FetchPack fetches a shallow (depth=1) packfile for wantSHA from gitURL via
// git smart HTTP (POST /git-upload-pack).
func (s *Source) FetchPack(ctx context.Context, gitURL, wantSHA string) (pack []byte, err error) {
	var reqBody bytes.Buffer
	writePktLine(&reqBody, "want "+wantSHA+" side-band-64k ofs-delta\n")
	writePktLine(&reqBody, "deepen 1\n")
	reqBody.WriteString("0000")
	writePktLine(&reqBody, "done\n")

	url := strings.TrimSuffix(gitURL, "/") + "/git-upload-pack"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, &reqBody)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-git-upload-pack-request")
	req.Header.Set("Accept", "application/x-git-upload-pack-result")

	res, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("POST %s: %w", url, err)
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("POST %s: %s", url, res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxPack+1))
	if err != nil {
		return nil, fmt.Errorf("POST %s: %w", url, err)
	}
	if len(raw) > maxPack {
		return nil, fmt.Errorf("POST %s: pack exceeds %d bytes", url, maxPack)
	}
	return demuxSideband(raw)
}

func (s *Source) get(ctx context.Context, url string) (body []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := s.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, res.Status)
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, maxPack+1))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", url, err)
	}
	if len(body) > maxPack {
		return nil, fmt.Errorf("GET %s: more than %d bytes", url, maxPack)
	}
	return body, nil
}

// parseRefs reads the advertisement of git-upload-pack, protocol version 0:
// pkt-lines of "<sha> <ref>", the first with capabilities after a NUL. An
// annotated tag is advertised twice, the second time peeled ("^{}") to its
// commit.
func parseRefs(body []byte) (map[string]TagRef, error) {
	tags := map[string]TagRef{}
	r := bufio.NewReader(bytes.NewReader(body))
	for {
		line, flush, err := readPktLine(r)
		if errors.Is(err, io.EOF) {
			return tags, nil
		}
		if err != nil {
			return nil, fmt.Errorf("info/refs: %w", err)
		}
		if flush {
			continue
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
			s := strings.TrimSuffix(string(line), "\n")
			if msg, ok := strings.CutPrefix(s, "ERR "); ok {
				return nil, fmt.Errorf("remote error: %s", msg)
			}
			if s == "NAK" || s == "packfile" || strings.HasPrefix(s, "shallow ") || strings.HasPrefix(s, "ACK ") {
				if s == "packfile" {
					inPack = true
				}
				continue
			}
			if len(line) > 0 && (line[0] == 1 || line[0] == 2 || line[0] == 3) {
				inPack = true
			} else {
				continue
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
		return nil, false, fmt.Errorf("not a git advertisement")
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
