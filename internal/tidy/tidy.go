// Package tidy makes the dependencies in package.json match what the app
// imports.
package tidy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/localpkg"
	"github.com/foalk-inc/udone/internal/npm"
)

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
}

type resolver interface {
	Resolve(ctx context.Context, reqs []string, lock []byte, frozen bool) ([]npm.Package, []byte, error)
}

// Result is what Tidy changed.
type Result struct {
	Manifest []byte   // the new package.json
	Lock     []byte   // the lock to install it from
	Added    []string // "name@range"
	Removed  []string // names
	Moved    []string // names, from dependencies to devDependencies
}

// Rejects what only looks like a package, such as the aliases "@/x" and "~/x".
var npmName = regexp.MustCompile(`^(@[a-z0-9-][a-z0-9._-]*/)?[a-z0-9-][A-Za-z0-9._-]*$`)

// Tidy makes "dependencies" in package.json match what src imports, and the
// local packages it reaches. A package that js.lock already holds is
// declared at that version, and another one at the newest version r allows,
// within the range a local package that imports it gives, of JSR when that
// range is "jsr:". devDependencies are left alone, but for a dependency that
// only tests use, which moves there. Tests are read for that alone: what only
// they import is not added, as tidy cannot tell the packages it would add
// there from those declared by hand. Local packages are left alone too, which
// only the app's author can declare. content and lock are package.json and
// js.lock as they are.
func Tidy(ctx context.Context, c compiler, r resolver, appDir string, content, lock []byte) (Result, error) {
	unchanged := Result{Manifest: content, Lock: lock}
	m, err := npm.ParseManifest(content)
	if err != nil {
		return Result{}, err
	}
	files, text, testText, err := sources(appDir)
	if err != nil {
		return Result{}, err
	}
	walked := &importmap.App{}
	if len(files) > 0 {
		walked, err = importmap.WalkApp(ctx, c, appDir, files)
		if err != nil {
			return Result{}, err
		}
	}
	locals, err := localpkg.Read(appDir)
	if err != nil {
		return Result{}, err
	}
	// The local packages' modules count too, those the app reaches.
	for name := range walked.Files {
		if file, ok := localpkg.File(locals, name); ok {
			content, err := os.ReadFile(file)
			if err != nil {
				return Result{}, err
			}
			text += "\n" + string(content)
		}
	}
	used := map[string]bool{}
	for specifier := range walked.Imports {
		if importmap.Provided(m.Udone.Plugins, specifier) {
			continue
		}
		if name := importmap.PackageName(specifier); npmName.MatchString(name) {
			used[name] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(used)) {
		if npm.IsViteTool(name) {
			return Result{}, fmt.Errorf("the app imports %q, a Vite package udone does not run", name)
		}
	}

	deps := maps.Clone(m.Dependencies)
	if deps == nil {
		deps = map[string]string{}
	}
	devDeps := maps.Clone(m.DevDependencies)
	if devDeps == nil {
		devDeps = map[string]string{}
	}
	result := unchanged
	for _, name := range slices.Sorted(maps.Keys(m.Dependencies)) {
		// Type-only imports vanish when compiled, so a mention also counts.
		if used[name] || mentions(text, name) || localpkg.Local(m.Dependencies[name]) {
			continue
		}
		delete(deps, name)
		if _, declared := devDeps[name]; !declared && mentions(testText, name) {
			// Kept, so that check still finds what the tests import.
			devDeps[name] = m.Dependencies[name]
			result.Moved = append(result.Moved, name)
		} else {
			result.Removed = append(result.Removed, name)
		}
	}
	var added []string
	for _, name := range slices.Sorted(maps.Keys(used)) {
		if !m.Declares(name) {
			added = append(added, name)
		}
	}
	if len(added) == 0 && len(result.Removed) == 0 && len(result.Moved) == 0 {
		return unchanged, nil
	}

	if len(added) > 0 {
		// The resolver prefers a version the lock already holds, so "*" keeps it.
		updated := m
		updated.Dependencies = maps.Clone(deps)
		for _, name := range added {
			updated.Dependencies[name] = wanted(locals, name)
		}
		packages, resolved, err := r.Resolve(ctx, updated.Reqs(), lock, false)
		if err != nil {
			return Result{}, err
		}
		result.Lock = resolved
		versions := versionsByName(packages)
		jsr := updated.JSR()
		for _, name := range added {
			published, declared := name, "^"
			if inRegistry, ok := jsr[name]; ok {
				published, declared = inRegistry, "jsr:^"
			}
			version, ok := versions[published]
			if !ok {
				return Result{}, fmt.Errorf("%s: no version resolved", name)
			}
			deps[name] = declared + version
			result.Added = append(result.Added, name+"@"+declared+version)
		}
	}

	replaced := map[string]map[string]string{"dependencies": deps}
	if len(result.Moved) > 0 {
		replaced["devDependencies"] = devDeps
	}
	result.Manifest, err = withDependencies(content, replaced)
	if err != nil {
		return Result{}, err
	}
	return result, nil
}

// wanted is the range to resolve name in: the first that a local package
// gives it, or else any. The resolver prefers a version the lock already
// holds. A local package's "jsr:" range makes name a JSR package of the app
// too, since the app's package.json is what resolves it.
func wanted(locals []localpkg.Package, name string) string {
	for _, p := range locals {
		if version, ok := p.Ranges[name]; ok {
			return version
		}
	}
	return "*"
}

// Fetch allows one version per name, so there is nothing to choose between.
func versionsByName(packages []npm.Package) map[string]string {
	versions := map[string]string{}
	for _, p := range packages {
		versions[p.Name] = p.Version
	}
	return versions
}

// sources lists every module and style sheet below src but the tests, with
// their text, and gives the tests' text apart. Unlike dev, tidy looks at all
// of them, not only what main.tsx reaches.
func sources(appDir string) (files []string, text, testText string, err error) {
	srcDir := filepath.Join(appDir, "src")
	if _, err := os.Stat(srcDir); errors.Is(err, fs.ErrNotExist) {
		return nil, "", "", nil
	}
	var all, tests strings.Builder
	err = filepath.WalkDir(srcDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if strings.HasSuffix(name, ".d.ts") {
			return nil
		}
		switch filepath.Ext(name) {
		case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".css":
		default:
			return nil
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(appDir, name)
		if err != nil {
			return err
		}
		if compat.IsTest(filepath.ToSlash(rel)) {
			tests.Write(content)
			tests.WriteByte('\n')
			return nil
		}
		files = append(files, name)
		all.Write(content)
		all.WriteByte('\n')
		return nil
	})
	return files, all.String(), tests.String(), err
}

// mentions reports whether name appears quoted, alone or before a subpath.
func mentions(text, name string) bool {
	for _, quote := range []string{`"`, `'`} {
		if strings.Contains(text, quote+name+quote) || strings.Contains(text, quote+name+"/") {
			return true
		}
	}
	return false
}

// withDependencies replaces the fields of replaced, such as "dependencies",
// keeping the other fields, their order and the line endings.
func withDependencies(content []byte, replaced map[string]map[string]string) ([]byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(content))
	if _, err := decoder.Token(); err != nil { // the opening brace
		return nil, fmt.Errorf("package.json: %w", err)
	}
	var keys []string
	fields := map[string]json.RawMessage{}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("package.json: %w", err)
		}
		key, ok := token.(string)
		if !ok {
			return nil, fmt.Errorf("package.json: unexpected %v", token)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("package.json: %w", err)
		}
		keys = append(keys, key)
		fields[key] = value
	}
	for _, key := range slices.Sorted(maps.Keys(replaced)) {
		if _, ok := fields[key]; !ok {
			keys = append(keys, key)
		}
		encoded, err := encodeJSON(replaced[key]) // sorted by name, as npm writes it
		if err != nil {
			return nil, err
		}
		fields[key] = encoded
	}

	var compact bytes.Buffer
	compact.WriteByte('{')
	for i, key := range keys {
		name, err := encodeJSON(key)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			compact.WriteByte(',')
		}
		compact.Write(name)
		compact.WriteByte(':')
		compact.Write(fields[key])
	}
	compact.WriteByte('}')
	var out bytes.Buffer
	if err := json.Indent(&out, compact.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	if bytes.Contains(content, []byte("\r\n")) {
		return bytes.ReplaceAll(out.Bytes(), []byte("\n"), []byte("\r\n")), nil
	}
	return out.Bytes(), nil
}

// encodeJSON keeps "<" and ">" in version ranges readable.
func encodeJSON(value any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}
