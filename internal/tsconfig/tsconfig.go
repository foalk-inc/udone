// Package tsconfig reads an app's tsconfig.json, which is the app's own: udone
// takes from it the aliases its imports use, and nothing else.
package tsconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// File is what udone reads of a tsconfig.json.
type File struct {
	Extends         extends `json:"extends"`
	CompilerOptions struct {
		BaseURL *string             `json:"baseUrl"`
		Paths   map[string][]string `json:"paths"`
	} `json:"compilerOptions"`
	Files      []string `json:"files"`
	Include    []string `json:"include"`
	References []struct {
		Path string `json:"path"`
	} `json:"references"`
}

// extends is a tsconfig.json's "extends", one name or several.
type extends []string

func (e *extends) UnmarshalJSON(data []byte) error {
	var one string
	if json.Unmarshal(data, &one) == nil {
		*e = extends{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(e))
}

// Read reads the tsconfig.json named name, which may have comments and
// trailing commas, as TypeScript allows.
func Read(name string) (File, error) {
	var f File
	content, err := os.ReadFile(name)
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(standard(content), &f); err != nil {
		return f, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

// oldHeader opens the tsconfig.json that udone 0.4.0 wrote for the editor,
// with "udone": {"tsconfig": true}: its paths point each import at types in
// the cache, which are no aliases of the app.
const oldHeader = "// Written by udone from package.json"

// WrittenByUdone reports whether the app's tsconfig.json is one udone 0.4.0
// wrote. Aliases leaves it out; whoever reads it says to delete it.
func WrittenByUdone(appDir string) bool {
	content, err := os.ReadFile(filepath.Join(appDir, "tsconfig.json"))
	return err == nil && strings.HasPrefix(string(content), oldHeader)
}

// Aliases are the paths of the app's tsconfig.json, or of what it extends,
// with every target made absolute: TypeScript takes them relative to the
// baseUrl, or else to the file that has them. A tsconfig.json without paths,
// as Vite's templates write it, takes them from the project it references
// whose include covers src, as the editor does for the files there; two such
// projects with different paths are an error. An app without the file, or
// with one udone cannot read, has none; whoever reads it says what is wrong.
func Aliases(appDir string) (map[string][]string, error) {
	if WrittenByUdone(appDir) {
		return nil, nil
	}
	name := filepath.Join(appDir, "tsconfig.json")
	if paths, _, base := aliases(name, map[string]bool{}); paths != nil {
		return absolute(paths, base), nil
	}
	f, err := Read(name)
	if err != nil {
		return nil, nil
	}
	src := filepath.Join(appDir, "src")
	var paths map[string][]string
	var from string // the referenced project paths come from
	for _, ref := range f.References {
		project := filepath.FromSlash(ref.Path)
		if !filepath.IsAbs(project) {
			project = filepath.Join(appDir, project)
		}
		if filepath.Ext(project) != ".json" {
			project = filepath.Join(project, "tsconfig.json")
		}
		if !covers(project, src) {
			continue
		}
		p, _, base := aliases(project, map[string]bool{})
		if p == nil {
			continue
		}
		p = absolute(p, base)
		if paths != nil && !maps.EqualFunc(paths, p, slices.Equal) {
			return nil, fmt.Errorf("tsconfig.json references %s and %s, which both include src with different paths: keep the aliases of src in one", rel(appDir, from), rel(appDir, project))
		}
		paths, from = p, project
	}
	return paths, nil
}

// absolute makes each target of paths absolute, base being the directory
// they are relative to.
func absolute(paths map[string][]string, base string) map[string][]string {
	for _, targets := range paths {
		for i, target := range targets {
			if !filepath.IsAbs(filepath.FromSlash(target)) {
				targets[i] = filepath.ToSlash(filepath.Join(base, filepath.FromSlash(target)))
			}
		}
	}
	return paths
}

// covers reports whether the project in the tsconfig file name includes the
// directory src, or files below it: an include pattern names src or a
// directory below it, or a directory above it followed by **. Without
// include or files, a project includes everything below it.
func covers(name, src string) bool {
	f, err := Read(name)
	if err != nil {
		return false
	}
	include := f.Include
	if include == nil && f.Files == nil {
		include = []string{"**/*"}
	}
	dir := filepath.Dir(name)
	for _, pattern := range include {
		p := filepath.FromSlash(pattern)
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		// The part before the first wildcard is a directory.
		literal, rest := p, ""
		if i := strings.IndexAny(p, "*?"); i >= 0 {
			literal = filepath.Dir(p[:i+1])
			rest = strings.TrimPrefix(p[len(literal):], string(filepath.Separator))
		}
		if within(literal, src) || (within(src, literal) && (rest == "" || strings.HasPrefix(rest, "**"))) {
			return true
		}
	}
	return false
}

// within reports whether path is dir or below it.
func within(path, dir string) bool {
	r, err := filepath.Rel(dir, path)
	return err == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

// rel is name as the app's files are named, relative to appDir.
func rel(appDir, name string) string {
	if r, err := filepath.Rel(appDir, name); err == nil {
		return filepath.ToSlash(r)
	}
	return name
}

// aliases reads the paths that name has, or else inherits, and the directory
// they are relative to. A file extends others in order, each overriding the
// last, and overrides them all.
func aliases(name string, seen map[string]bool) (paths map[string][]string, baseSet bool, base string) {
	if seen[name] {
		return nil, false, ""
	}
	seen[name] = true
	defer delete(seen, name)
	f, err := Read(name)
	if err != nil {
		return nil, false, ""
	}
	dir := filepath.Dir(name)
	for _, parent := range f.Extends {
		// A package's config holds no aliases of the app.
		p := filepath.FromSlash(parent)
		if !strings.HasPrefix(parent, ".") && !filepath.IsAbs(p) {
			continue
		}
		file := p
		if !filepath.IsAbs(p) {
			file = filepath.Join(dir, p)
		}
		if filepath.Ext(file) != ".json" {
			file += ".json"
		}
		p2, set, b := aliases(file, seen)
		if p2 != nil {
			paths = p2
			if !baseSet {
				base = b
			}
		}
		if set {
			baseSet, base = true, b
		}
	}
	if f.CompilerOptions.BaseURL != nil {
		b := filepath.FromSlash(*f.CompilerOptions.BaseURL)
		if !filepath.IsAbs(b) {
			b = filepath.Join(dir, b)
		}
		baseSet, base = true, b
	}
	if f.CompilerOptions.Paths != nil {
		paths = f.CompilerOptions.Paths
		if !baseSet {
			base = dir
		}
	}
	return paths, baseSet, base
}

// standard turns the JSON with comments and trailing commas that
// tsconfig.json may hold into standard JSON.
func standard(content []byte) []byte {
	content = bytes.TrimPrefix(content, []byte("\uFEFF"))
	out := make([]byte, 0, len(content))
	for i := 0; i < len(content); i++ {
		switch c := content[i]; {
		case c == '"':
			// A string, escapes included, as it is.
			j := i + 1
			for ; j < len(content) && content[j] != '"'; j++ {
				if content[j] == '\\' {
					j++
				}
			}
			out = append(out, content[i:min(j+1, len(content))]...)
			i = j
		case c == '/' && i+1 < len(content) && content[i+1] == '/':
			for i < len(content) && content[i] != '\n' {
				i++
			}
			out = append(out, '\n')
		case c == '/' && i+1 < len(content) && content[i+1] == '*':
			end := strings.Index(string(content[i+2:]), "*/")
			if end < 0 {
				return append(out, content[i:]...) // leave unterminated comment so JSON fails
			}
			i += end + 3
			out = append(out, ' ')
		case c == '}' || c == ']':
			// Drop a comma before it, with only space between.
			k := len(out) - 1
			for k >= 0 && strings.ContainsRune(" \t\r\n", rune(out[k])) {
				k--
			}
			if k >= 0 && out[k] == ',' {
				out = append(out[:k], out[k+1:]...)
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}
