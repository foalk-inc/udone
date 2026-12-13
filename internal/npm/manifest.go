package npm

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/foalk-inc/udone/internal/localpkg"
)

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
	return m, nil
}

// Reqs lists every dependency of npm as "name@range", sorted: not a local
// package, which a file: range names, and which npm does not have.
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
		reqs = append(reqs, name+"@"+version)
	}
	slices.Sort(reqs)
	return reqs
}

// Declares reports whether name is a dependency of either kind.
func (m Manifest) Declares(name string) bool {
	_, dependency := m.Dependencies[name]
	_, dev := m.DevDependencies[name]
	return dependency || dev
}
