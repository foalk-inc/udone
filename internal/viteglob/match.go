package viteglob

import (
	"io/fs"
	"path"
	"slices"
	"strings"
)

// match lists, sorted, the app files that one of include matches and none of
// exclude does. A pattern is slash-separated and relative to the app; * and ?
// stay within a path segment, ** spans any number of them, [...] is a class
// and {a,b} picks one of its parts. Dot files and folders, node_modules and
// dist are never matched, as Vite leaves node_modules out.
func match(app fs.FS, include, exclude []string) ([]string, error) {
	var inc, exc []string
	for _, p := range include {
		inc = append(inc, braces(p)...)
	}
	for _, p := range exclude {
		exc = append(exc, braces(p)...)
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range inc {
		root := staticRoot(p)
		if _, err := fs.Stat(app, root); err != nil {
			continue // nothing there to match
		}
		err := fs.WalkDir(app, root, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if name != root && Skipped(d.Name()) {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if d.IsDir() || seen[name] || !matches(p, name) {
				return nil
			}
			if slices.ContainsFunc(exc, func(e string) bool { return matches(e, name) }) {
				return nil
			}
			seen[name] = true
			out = append(out, name)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(out)
	return out, nil
}

// Skipped reports whether a file or folder named base is never matched, nor
// looked into: a dot file or folder, node_modules or dist.
func Skipped(base string) bool {
	return strings.HasPrefix(base, ".") || base == "node_modules" || base == "dist"
}

// staticRoot is the directory a pattern's walk starts in: its segments
// before the first that holds a wildcard.
func staticRoot(p string) string {
	segs := strings.Split(p, "/")
	var root []string
	for _, s := range segs[:len(segs)-1] {
		if strings.ContainsAny(s, "*?[{") {
			break
		}
		root = append(root, s)
	}
	if len(root) == 0 {
		return "."
	}
	return strings.Join(root, "/")
}

// matches reports whether the slash path name matches the pattern p, which
// has no braces left.
func matches(p, name string) bool {
	return matchSegs(strings.Split(p, "/"), strings.Split(name, "/"))
}

func matchSegs(p, n []string) bool {
	for len(p) > 0 {
		if p[0] == "**" {
			for i := 0; i <= len(n); i++ {
				if matchSegs(p[1:], n[i:]) {
					return true
				}
			}
			return false
		}
		if len(n) == 0 {
			return false
		}
		if ok, err := path.Match(p[0], n[0]); err != nil || !ok {
			return false
		}
		p, n = p[1:], n[1:]
	}
	return len(n) == 0
}

// braces expands each {a,b} of p, innermost alternatives included, into the
// patterns it stands for.
func braces(p string) []string {
	open := strings.IndexByte(p, '{')
	if open < 0 {
		return []string{p}
	}
	depth, close, parts, start := 0, -1, []string(nil), open+1
	for i := open; i < len(p); i++ {
		switch p[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				close = i
			}
		case ',':
			if depth == 1 {
				parts = append(parts, p[start:i])
				start = i + 1
			}
		}
		if close >= 0 {
			break
		}
	}
	if close < 0 {
		return []string{p} // unbalanced: taken as written
	}
	parts = append(parts, p[start:close])
	var out []string
	for _, part := range parts {
		out = append(out, braces(p[:open]+part+p[close+1:])...)
	}
	return out
}

// Match lists, sorted, the app files that the patterns match, as Module
// gives them.
func Match(app fs.FS, patterns []string) ([]string, error) {
	return match(app, patterns, nil)
}

// Roots are the directories, sorted, where the patterns' walks start, which
// dev watches for files that come and go.
func Roots(patterns []string) []string {
	var dirs []string
	for _, p := range patterns {
		for _, e := range braces(p) {
			if root := staticRoot(e); !slices.Contains(dirs, root) {
				dirs = append(dirs, root)
			}
		}
	}
	slices.Sort(dirs)
	return dirs
}

// Matches reports whether one of patterns, as Module gives them, matches the
// app file name.
func Matches(patterns []string, name string) bool {
	for _, p := range patterns {
		for _, e := range braces(p) {
			if matches(e, name) {
				return true
			}
		}
	}
	return false
}
