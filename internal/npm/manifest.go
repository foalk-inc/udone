package npm

import (
	"encoding/json"
	"fmt"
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

// Declares reports whether name is a dependency of either kind.
func (m Manifest) Declares(name string) bool {
	_, dependency := m.Dependencies[name]
	_, dev := m.DevDependencies[name]
	return dependency || dev
}

// DeclaredPackage returns the declared dependency name that specifier imports
// (exact match or "<name>/..." subpath), choosing the longest match when
// nested.
func (m Manifest) DeclaredPackage(specifier string) (string, bool) {
	best := ""
	for _, deps := range []map[string]string{m.Dependencies, m.DevDependencies} {
		for name := range deps {
			if (specifier == name || strings.HasPrefix(specifier, name+"/")) && len(name) > len(best) {
				best = name
			}
		}
	}
	return best, best != ""
}
