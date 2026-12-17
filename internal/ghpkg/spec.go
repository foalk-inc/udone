// Package ghpkg reads packages straight from a git repository's tags, Go's
// way: the author pushes a tag, and the consumer fetches the source at that
// tag, records a hash of its files and compiles its TypeScript itself.
//
// Only github: is written so far, but nothing but Host is GitHub's: tags
// are listed with git's own smart HTTP, which every git host speaks, and the
// hash is over the files, not the archive's bytes.
//
// It is an experiment, reached only with UDONE_EXPERIMENTAL=1.
package ghpkg

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/mod/semver"
)

// Spec is a dependency written "github:owner/repo#ref" in package.json.
type Spec struct {
	Host        string // the shorthand before ":", such as "github"
	Owner, Repo string
	// Tag is the tag asked for by name, as "#v1.2.0" asks; empty when Range
	// is set.
	Tag string
	// Range is a semver range over the tags, as "#semver:^1.2.0" (npm's form)
	// or "#^1.2.0" asks.
	Range string
}

var repoPart = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// IsSpec reports whether text, the value of a dependency in package.json,
// names a git host, as "github:owner/repo#v1.2.0" does.
func IsSpec(text string) bool {
	host, _, ok := strings.Cut(text, ":")
	return ok && isKnownHost(host)
}

// ParseSpec reads text, the value of a dependency in package.json.
func ParseSpec(text string) (Spec, error) {
	host, rest, ok := strings.Cut(text, ":")
	if !ok || !isKnownHost(host) {
		return Spec{}, fmt.Errorf("%q is not a dependency on a git host udone knows (github:)", text)
	}
	repo, ref, ok := strings.Cut(rest, "#")
	if !ok || ref == "" {
		return Spec{}, fmt.Errorf("%q: name a tag or a range after #, such as #v1.2.0 or #semver:^1.2.0; a branch is not a version", text)
	}
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || !repoPart.MatchString(owner) || !repoPart.MatchString(name) {
		return Spec{}, fmt.Errorf("%q: want %s:owner/repo#ref", text, host)
	}
	s := Spec{Host: host, Owner: owner, Repo: strings.TrimSuffix(name, ".git")}
	if r, ok := strings.CutPrefix(ref, "semver:"); ok {
		s.Range = r
	} else if strings.ContainsAny(ref[:1], "^~*<>=") {
		s.Range = ref
	} else {
		s.Tag = ref
	}
	if s.Range != "" {
		if _, err := parseRange(s.Range); err != nil {
			return Spec{}, fmt.Errorf("%q: %w", text, err)
		}
	}
	return s, nil
}

// String formats s back into its dependency specifier form.
func (s Spec) String() string {
	if s.Tag != "" {
		return s.Host + ":" + s.Owner + "/" + s.Repo + "#" + s.Tag
	}
	return s.Host + ":" + s.Owner + "/" + s.Repo + "#semver:" + s.Range
}

// Pick chooses the tag s asks for among tags (name to commit): the tag of
// that name, or the newest release version in the range. It returns the
// tag, its commit and the version, without a "v".
func (s Spec) Pick(tags map[string]string) (tag, commit, version string, err error) {
	if s.Tag != "" {
		commit, ok := tags[s.Tag]
		if !ok {
			return "", "", "", fmt.Errorf("%s: no tag %s", s, s.Tag)
		}
		v := canonical(s.Tag)
		if v == "" {
			return "", "", "", fmt.Errorf("%s: tag %s is not a semver version", s, s.Tag)
		}
		return s.Tag, commit, v[1:], nil
	}
	r, err := parseRange(s.Range)
	if err != nil {
		return "", "", "", err
	}
	best := ""
	for name := range tags {
		v := canonical(name)
		if v == "" || semver.Prerelease(v) != "" || !r.allows(v) {
			continue
		}
		if best == "" || semver.Compare(v, canonical(best)) > 0 ||
			semver.Compare(v, canonical(best)) == 0 && name < best { // v1.2.0 and 1.2.0: one, the same each time
			best = name
		}
	}
	if best == "" {
		return "", "", "", fmt.Errorf("%s: no tag in the range", s)
	}
	return best, tags[best], canonical(best)[1:], nil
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
