package npm

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/localpkg"
)

// jsrPrefix starts a declaration of a JSR package, as "jsr:^0.31.0", the form
// pnpm and Deno write in package.json.
const jsrPrefix = "jsr:"

// Manifest is the part of package.json that udone reads.
type Manifest struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Udone           struct {
		Plugins []string `json:"plugins"` // sorted by ParseManifest
	} `json:"udone"`
}

// ParseManifest reads package.json content.
func ParseManifest(content []byte) (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(content, &m); err != nil {
		return m, fmt.Errorf("package.json: %w", err)
	}
	slices.Sort(m.Udone.Plugins)
	for _, deps := range []map[string]string{m.Dependencies, m.DevDependencies} {
		for _, name := range slices.Sorted(maps.Keys(deps)) {
			version, ok := strings.CutPrefix(deps[name], jsrPrefix)
			if !ok {
				continue
			}
			if !jsrNamed(name) {
				return m, fmt.Errorf("package.json: %q is declared as a JSR package, whose names are @scope/name", name)
			}
			if strings.Contains(version, "@") {
				return m, fmt.Errorf(`package.json: %q: %q: declare a JSR package by its own name, as "%s": "jsr:^1.0.0"`, name, deps[name], name)
			}
		}
	}
	return m, nil
}

// jsrNamed reports whether name is a JSR package's, @scope/name.
func jsrNamed(name string) bool {
	scope, rest, ok := strings.Cut(strings.TrimPrefix(name, "@"), "/")
	return strings.HasPrefix(name, "@") && ok && scope != "" && rest != "" && !strings.Contains(rest, "/")
}

// jsrName is the name npm.jsr.io publishes the JSR package name, such as
// @qumo/moq, under: @jsr/qumo__moq. ParseManifest has checked name.
func jsrName(name string) string {
	scope, rest, _ := strings.Cut(strings.TrimPrefix(name, "@"), "/")
	return JSRScope + scope + "__" + rest
}

// JSR maps the name the app imports each JSR package by, as package.json
// declares it, to the name npm.jsr.io publishes it under.
func (m Manifest) JSR() map[string]string {
	found := map[string]string{}
	for _, deps := range []map[string]string{m.DevDependencies, m.Dependencies} {
		for name, version := range deps {
			if !strings.HasPrefix(version, jsrPrefix) {
				delete(found, name) // dependencies wins, as in Reqs
				continue
			}
			found[name] = jsrName(name)
		}
	}
	if len(found) == 0 {
		return nil
	}
	return found
}

// Reqs lists every dependency of a registry as "name@range", sorted: not a
// local package, which a file: range names, and which no registry has. A JSR
// package is named as npm.jsr.io publishes it.
func (m Manifest) Reqs() []string {
	merged := map[string]string{}
	for name, version := range m.DevDependencies {
		merged[name] = version
	}
	for name, version := range m.Dependencies {
		merged[name] = version
	}
	for name, version := range merged {
		if localpkg.Local(version) {
			delete(merged, name)
		}
	}
	if len(merged) == 0 {
		return nil
	}
	reqs := make([]string, 0, len(merged))
	for name, version := range merged {
		if jsr, ok := strings.CutPrefix(version, jsrPrefix); ok {
			name, version = jsrName(name), jsr
		}
		reqs = append(reqs, name+"@"+version)
	}
	slices.Sort(reqs)
	return reqs
}

// CheckJSRNames returns an error when a name the app imports a JSR package
// by, as jsr maps them, is also the name of a package in the tree. The import
// map has one entry for a name, which every module of the page shares, so the
// importers of the npm package would get the JSR one.
func CheckJSRNames(jsr map[string]string, packages []Package) error {
	for _, p := range packages {
		if published, ok := jsr[p.Name]; ok {
			return fmt.Errorf(`%s: one name, two packages: package.json declares the JSR package %s by it, and a package depends on the npm package %s; `+
				`the page can import only one of them by that name, so declare the npm package instead, or drop what depends on it`, p.Name, published, p.ID)
		}
	}
	return nil
}

// Declares reports whether name is a dependency of either kind.
func (m Manifest) Declares(name string) bool {
	_, dependency := m.Dependencies[name]
	_, dev := m.DevDependencies[name]
	return dependency || dev
}
