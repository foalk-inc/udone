package npm

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Manifest is the part of package.json that udone reads.
type Manifest struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	Udone           struct {
		Plugins []string                   `json:"plugins"` // sorted by ParseManifest
		Proxy   map[string]json.RawMessage `json:"proxy"`   // path prefix to origin, for dev, which reads it

		// Read only to say that udone no longer reads them: see Gone.
		CompilerOptions json.RawMessage `json:"compilerOptions"`
		Tsconfig        json.RawMessage `json:"tsconfig"`

		// Experiments are the names of the experiments the app turns on;
		// package experiment reads them.
		Experiments []string `json:"experiments"`
		// Prerender lists pages, as URL paths, that the prerender
		// experiment renders though no link reaches them, such as "/404".
		Prerender []string `json:"prerender"`
	} `json:"udone"`
}

// ParseManifest reads package.json content.
func ParseManifest(content []byte) (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(content, &m); err != nil {
		return m, fmt.Errorf("package.json: %w", err)
	}
	slices.Sort(m.Udone.Plugins)
	return m, nil
}

// Reqs lists every dependency as "name@range", sorted, but for Vite's: see
// ViteTools.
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
	if len(merged) == 0 {
		return nil
	}
	reqs := make([]string, 0, len(merged))
	for name, version := range merged {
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

// Gone lists the fields of "udone" that 0.4.0 read and udone no longer does,
// as package.json writes them: compilerOptions, whose aliases are gone but
// for @/, which is src/, and tsconfig, as udone writes no tsconfig.json.
func (m Manifest) Gone() []string {
	var gone []string
	if m.Udone.CompilerOptions != nil {
		gone = append(gone, "udone.compilerOptions")
	}
	if m.Udone.Tsconfig != nil {
		gone = append(gone, "udone.tsconfig")
	}
	return gone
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

// solidMajor is the one major version an npm range allows, as in ^1.9.12,
// ~1.9, 1.x, 1.9.12 or =v1. A range that starts with > or < may reach
// another major, so it does not match.
var solidMajor = regexp.MustCompile(`^\s*(?:[\^~]|=)?\s*v?(\d+)(?:[.\s]|$)`)

// SolidBeforeTwo is the range declared for solid-js when it asks for a
// version before 2.0, or empty. udone compiles Solid with the official Solid
// 2.0 compiler, whose output needs Solid 2's runtime (ADR 0001), so an app on
// Solid 1 must move first. A range udone cannot read as one major is left
// alone: the resolver then settles it.
func (m Manifest) SolidBeforeTwo() string {
	for _, deps := range []map[string]string{m.Dependencies, m.DevDependencies} {
		r, ok := deps["solid-js"]
		if !ok || strings.Contains(r, "||") {
			continue
		}
		found := solidMajor.FindStringSubmatch(r)
		if found != nil && (found[1] == "0" || found[1] == "1") {
			return r
		}
	}
	return ""
}

// Declares reports whether name is a dependency of either kind.
func (m Manifest) Declares(name string) bool {
	_, dependency := m.Dependencies[name]
	_, dev := m.DevDependencies[name]
	return dependency || dev
}
