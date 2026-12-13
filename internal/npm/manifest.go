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
		Plugins []string          `json:"plugins"` // sorted by ParseManifest
		Proxy   map[string]string `json:"proxy"`   // path prefix to origin, for dev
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
			if _, err := JSRName(name); err != nil {
				return m, fmt.Errorf("package.json: %w", err)
			}
			if strings.Contains(version, "@") {
				return m, fmt.Errorf(`package.json: %q: %q: declare a JSR package by its own name, as "%s": "jsr:^1.0.0"`, name, deps[name], name)
			}
		}
	}
	return m, nil
}

// JSRName is the name npm.jsr.io publishes the JSR package name, such as
// @qumo/moq, under: @jsr/qumo__moq.
func JSRName(name string) (string, error) {
	scope, rest, ok := strings.Cut(strings.TrimPrefix(name, "@"), "/")
	if !strings.HasPrefix(name, "@") || !ok || scope == "" || rest == "" || strings.Contains(rest, "/") {
		return "", fmt.Errorf("%q is declared as a JSR package, whose names are @scope/name", name)
	}
	return JSRScope + scope + "__" + rest, nil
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
			if published, err := JSRName(name); err == nil {
				found[name] = published
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	return found
}

// Reqs lists every dependency of a registry as "name@range", sorted: not a
// local package, which a file: range names, and which no registry has, nor
// Vite's own (see ViteTools). A JSR package is named as npm.jsr.io publishes it.
func (m Manifest) Reqs() []string {
	merged := map[string]string{}
	for name, version := range m.DevDependencies {
		merged[name] = version
	}
	for name, version := range m.Dependencies {
		merged[name] = version
	}
	for _, name := range m.ViteTools() {
		delete(merged, name)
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
			if published, err := JSRName(name); err == nil {
				name, version = published, jsr
			}
		}
		reqs = append(reqs, name+"@"+version)
	}
	slices.Sort(reqs)
	return reqs
}

// ViteTools lists, sorted, the dependencies that are Vite's own, such as
// vite, @vitejs/plugin-react, vite-plugin-solid and @tailwindcss/vite. They
// run in Node to build the app, which udone does instead, so udone does not
// fetch them: an app moved from Vite may still declare them.
func (m Manifest) ViteTools() []string {
	var tools []string
	for _, deps := range []map[string]string{m.Dependencies, m.DevDependencies} {
		for name := range deps {
			if IsViteTool(name) && !slices.Contains(tools, name) {
				tools = append(tools, name)
			}
		}
	}
	slices.Sort(tools)
	return tools
}

// IsViteTool reports whether the package named name is Vite's own: vite,
// one under @vitejs, or one whose name starts with vite- or ends in -vite.
func IsViteTool(name string) bool {
	scope, base, scoped := strings.Cut(name, "/")
	if !scoped {
		base = scope
	} else if scope == "@vitejs" {
		return true
	}
	return base == "vite" || strings.HasPrefix(base, "vite-") || strings.HasSuffix(base, "-vite")
}

// Declares reports whether name is a dependency of either kind.
func (m Manifest) Declares(name string) bool {
	_, dependency := m.Dependencies[name]
	_, dev := m.DevDependencies[name]
	return dependency || dev
}
