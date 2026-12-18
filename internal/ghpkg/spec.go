// Package ghpkg reads packages straight from a git repository's tags, Go's
// way: the author pushes a tag, and the consumer fetches the source at that
// tag, records a hash of its files and compiles its TypeScript itself.
//
// It is an experiment, enabled via "packages" in udone.experiments.
package ghpkg

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/mod/semver"
)

// Spec is a git package dependency, declared canonically as
// "<host>/<path>": "git:<version>" in package.json (for example,
// "github.com/udone-dev/synctest": "git:^0.3.0").
type Spec struct {
	Host string // lowercase host, e.g. "github.com", "gitlab.com", "git.example.com"
	Path string // slash-separated repo path without .git, e.g. "udone-dev/synctest", "org/team/repo"
	// Tag is the exact semver tag asked for, as "git:v1.2.0" asks; empty when
	// Range is set.
	Tag string
	// Range is a semver range over the tags, as "git:^1.2.0" or "git:1.2.0"
	// asks.
	Range string
}

var (
	hostPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`)
	repoPart    = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
)

func isValidHost(host string) bool {
	return hostPattern.MatchString(host) && !strings.Contains(host, "..")
}

func isValidRepoPath(repoPath string) bool {
	if repoPath == "" || strings.HasSuffix(repoPath, ".git") {
		return false
	}
	for seg := range strings.SplitSeq(repoPath, "/") {
		if seg == "" || seg == "." || seg == ".." || !repoPart.MatchString(seg) {
			return false
		}
	}
	return true
}

// IsSpec reports whether declared, the value of a dependency in package.json,
// names a git dependency ("git:...", or legacy "github:...", "gitlab:...",
// "git+https://..." so ParseSpec can reject them with migration guidance).
func IsSpec(declared string) bool {
	return strings.HasPrefix(declared, "git:") ||
		strings.HasPrefix(declared, "git+https://") ||
		strings.HasPrefix(declared, "github:") ||
		strings.HasPrefix(declared, "gitlab:")
}

// ParseSpec reads a dependency declaration (name, declared) from package.json.
// Only "<host>/<path>": "git:<version>" is accepted; legacy forms ("github:",
// "gitlab:", "git+https://") are rejected with migration guidance.
func ParseSpec(name, declared string) (Spec, error) {
	if ref, ok := strings.CutPrefix(declared, "git:"); ok {
		host, repoPath, hasSlash := strings.Cut(name, "/")
		if !hasSlash || strings.HasPrefix(name, "@") || !isValidHost(host) || !isValidRepoPath(repoPath) {
			return Spec{}, fmt.Errorf(`%q: %q: declare a git package by its canonical host/path name, as "github.com/owner/repo": "git:^1.0.0"`, name, declared)
		}
		tag, rng, err := parseRef(ref)
		if err != nil {
			return Spec{}, fmt.Errorf("%q: %q: %w", name, declared, err)
		}
		return Spec{Host: host, Path: repoPath, Tag: tag, Range: rng}, nil
	}
	return Spec{}, legacyGitError(name, declared)
}

func legacyGitError(name, declared string) error {
	if canon, suggested, ok := suggestCanonical(name, declared); ok {
		return fmt.Errorf("%q: %q: use canonical git syntax %q: %q", name, declared, canon, suggested)
	}
	return fmt.Errorf(`%q: %q: declare a git package as "<host>/<path>": "git:<version>", for example "github.com/owner/repo": "git:^1.0.0"`, name, declared)
}

func suggestCanonical(name, declared string) (canon, suggested string, ok bool) {
	var host, rawRepo string
	switch {
	case strings.HasPrefix(declared, "github:"):
		host = "github.com"
		rawRepo = strings.TrimPrefix(declared, "github:")
	case strings.HasPrefix(declared, "gitlab:"):
		host = "gitlab.com"
		rawRepo = strings.TrimPrefix(declared, "gitlab:")
	case strings.HasPrefix(declared, "git+https://"):
		rest := strings.TrimPrefix(declared, "git+https://")
		var hasSlash bool
		host, rawRepo, hasSlash = strings.Cut(rest, "/")
		if !hasSlash {
			return "", "", false
		}
	default:
		return "", "", false
	}

	repo, ref, hasHash := strings.Cut(rawRepo, "#")
	if !hasHash {
		// e.g. "owner/repo": "github:^0.3.0"
		if host == "git+https://" || strings.Contains(name, "/") && !strings.HasPrefix(name, "@") {
			if tag, rng, err := parseRef(rawRepo); err == nil {
				spec := Spec{Host: host, Path: strings.TrimSuffix(name, ".git"), Tag: tag, Range: rng}
				if !strings.HasPrefix(name, host+"/") && isValidRepoPath(spec.Path) {
					return spec.CanonicalName(), spec.String(), true
				}
			}
		}
		return "", "", false
	}
	repo = strings.TrimSuffix(repo, ".git")
	if !isValidHost(host) || !isValidRepoPath(repo) {
		return "", "", false
	}
	tag, rng, err := parseRef(ref)
	if err != nil {
		return "", "", false
	}
	spec := Spec{Host: host, Path: repo, Tag: tag, Range: rng}
	return spec.CanonicalName(), spec.String(), true
}

func parseRef(ref string) (tag, rng string, err error) {
	ref, explicitSemver := strings.CutPrefix(ref, "semver:")
	if ref == "" {
		return "", "", fmt.Errorf("name a semver tag or range after git:, such as git:^1.2.0 or git:v1.2.0; a branch is not a version")
	}
	if ref == "*" || strings.ContainsAny(ref[:1], "^~<>=") {
		if _, err := parseRange(ref); err != nil {
			return "", "", err
		}
		return "", ref, nil
	}
	if _, err := parseRange(ref); err == nil && !strings.HasPrefix(ref, "v") {
		return "", ref, nil
	}
	if explicitSemver && canonical(ref) == "" {
		if _, err := parseRange(ref); err != nil {
			return "", "", err
		}
	}
	if canonical(ref) == "" {
		return "", "", fmt.Errorf("%q is not a semver version; a branch is not a version", ref)
	}
	return ref, "", nil
}

// CanonicalName returns the package's canonical name, "<host>/<path>".
func (s Spec) CanonicalName() string {
	return s.Host + "/" + s.Path
}

// String formats s back into its canonical dependency specifier value,
// "git:<version>".
func (s Spec) String() string {
	if s.Range != "" {
		return "git:" + s.Range
	}
	return "git:" + s.Tag
}

// Pick chooses the tag s asks for among tags (name to TagRef): the tag of
// that name, or the newest release version in the range. For a monorepo
// subdirectory (subdir != ""), it requires Go's "<subdir>/<tag>" convention.
// It returns the tag, its TagRef and the version, without a "v".
func (s Spec) Pick(tags map[string]TagRef, subdir string) (tag string, ref TagRef, version string, err error) {
	prefix := ""
	if subdir != "" {
		prefix = subdir + "/"
	}
	if s.Tag != "" {
		wantTag := prefix + s.Tag
		ref, ok := tags[wantTag]
		if !ok {
			return "", TagRef{}, "", fmt.Errorf("%s: no tag %s", s.CanonicalName(), wantTag)
		}
		v := canonical(s.Tag)
		if v == "" {
			return "", TagRef{}, "", fmt.Errorf("%s: tag %s is not a semver version", s.CanonicalName(), s.Tag)
		}
		return wantTag, ref, v[1:], nil
	}
	r, err := parseRange(s.Range)
	if err != nil {
		return "", TagRef{}, "", err
	}
	best, bestVersion := "", ""
	for name := range tags {
		rest, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}
		v := canonical(rest)
		if v == "" || semver.Prerelease(v) != "" || !r.allows(v) {
			continue
		}
		if best == "" || semver.Compare(v, bestVersion) > 0 ||
			semver.Compare(v, bestVersion) == 0 && name < best { // v1.2.0 and 1.2.0: one, the same each time
			best, bestVersion = name, v
		}
	}
	if best == "" {
		if prefix != "" {
			return "", TagRef{}, "", fmt.Errorf("%s: no tag %s<version> in the range", s.CanonicalName(), prefix)
		}
		return "", TagRef{}, "", fmt.Errorf("%s: no tag in the range", s.CanonicalName())
	}
	return best, tags[best], bestVersion[1:], nil
}

// canonical is a tag as a semver version "vX.Y.Z[-pre]", or "" if it is not
// one with all three numbers.
func canonical(tag string) string {
	v := tag
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	if !semver.IsValid(v) || semver.Canonical(v) != strings.SplitN(v, "+", 2)[0] {
		return "" // v1.2 is valid to semver, but no tag a release would have
	}
	return semver.Canonical(v)
}

// versionRange is [low, high): high "" has no bound.
type versionRange struct{ low, high string }

func (r versionRange) allows(v string) bool {
	return semver.Compare(v, r.low) >= 0 && (r.high == "" || semver.Compare(v, r.high) < 0)
}

var rangeForm = regexp.MustCompile(`^(\^|~|>=)?v?(\d+)\.(\d+)\.(\d+)$`)

// parseRange reads the forms package.json mostly has: ^1.2.3, ~1.2.3,
// >=1.2.3, 1.2.3 and *. Others are left for later.
func parseRange(text string) (versionRange, error) {
	if text == "*" {
		return versionRange{low: "v0.0.0"}, nil
	}
	m := rangeForm.FindStringSubmatch(text)
	if m == nil {
		return versionRange{}, fmt.Errorf("range %q: only ^x.y.z, ~x.y.z, >=x.y.z, x.y.z and * so far", text)
	}
	n := [3]int{}
	for i := range n {
		v, err := strconv.Atoi(m[i+2])
		if err != nil {
			return versionRange{}, fmt.Errorf("range %q: %w", text, err)
		}
		n[i] = v
	}
	low := fmt.Sprintf("v%d.%d.%d", n[0], n[1], n[2])
	switch m[1] {
	case "":
		return versionRange{low: low, high: fmt.Sprintf("v%d.%d.%d", n[0], n[1], n[2]+1)}, nil
	case ">=":
		return versionRange{low: low}, nil
	case "~":
		return versionRange{low: low, high: fmt.Sprintf("v%d.%d.0", n[0], n[1]+1)}, nil
	}
	switch { // ^, as npm reads it below 1.0.0
	case n[0] > 0:
		return versionRange{low: low, high: fmt.Sprintf("v%d.0.0", n[0]+1)}, nil
	case n[1] > 0:
		return versionRange{low: low, high: fmt.Sprintf("v0.%d.0", n[1]+1)}, nil
	}
	return versionRange{low: low, high: fmt.Sprintf("v0.0.%d", n[2]+1)}, nil
}
