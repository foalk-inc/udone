package npm

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// jsrPrefix starts a declaration of a JSR package, as "jsr:^0.31.0", the form
// pnpm and Deno write in package.json.
const jsrPrefix = "jsr:"

// npmPrefix starts npm's alias, as "npm:@jsr/qumo__moq@^0.31.0", the form
// npx jsr add writes for a JSR package. udone reads that one and no other.
const npmPrefix = "npm:"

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
			if err := checkDeclaration(name, deps[name]); err != nil {
				return m, fmt.Errorf("package.json: %w", err)
			}
		}
	}
	return m, nil
}

// checkDeclaration reports a declaration that udone does not read: a JSR
// package under another name than its own, and an npm alias of anything but
// a JSR package under its own name.
func checkDeclaration(name, declared string) error {
	if version, ok := strings.CutPrefix(declared, jsrPrefix); ok {
		if _, err := JSRName(name); err != nil {
			return err
		}
		if strings.Contains(version, "@") {
			return fmt.Errorf(`%q: %q: declare a JSR package by its own name, as "%s": "jsr:^1.0.0"`, name, declared, name)
		}
		return nil
	}
	aliased, ok := strings.CutPrefix(declared, npmPrefix)
	if !ok {
		return nil
	}
	published, version := splitAlias(aliased)
	own, isJSR := jsrOwnName(published)
	if isJSR && name == own && version != "" {
		return nil
	}
	if isJSR && name == own {
		return fmt.Errorf(`%q: %q: give the range, as "%s": "npm:%s@<range>"`, name, declared, own, published)
	}
	if version == "" {
		version = "<range>" // none was given, so none is suggested
	}
	if isJSR {
		return fmt.Errorf(`%q: %q: declare a JSR package by its own name, as "%s": "jsr:%s" or "%s": "npm:%s@%s"`, name, declared, own, version, own, published, version)
	}
	return fmt.Errorf(`%q: %q: udone reads no npm aliases but those of JSR packages; declare %s by its own name, as "%s": "%s"`, name, declared, published, published, version)
}

// splitAlias splits what follows "npm:" into the package's name and range,
// as "@jsr/qumo__moq@^0.31.0" into "@jsr/qumo__moq" and "^0.31.0". With no
// range, version is empty.
func splitAlias(aliased string) (name, version string) {
	at := strings.LastIndex(aliased, "@")
	if at <= 0 {
		return aliased, ""
	}
	return aliased[:at], aliased[at+1:]
}

// jsrOwnName is the JSR name of a package npm.jsr.io publishes, such as
// @qumo/moq for @jsr/qumo__moq, and whether published is one.
func jsrOwnName(published string) (string, bool) {
	rest, ok := strings.CutPrefix(published, JSRScope)
	scope, name, found := strings.Cut(rest, "__")
	if !ok || !found || scope == "" || name == "" {
		return "", false
	}
	return "@" + scope + "/" + name, true
}

// jsrRange is the range of a JSR package's declaration, as "jsr:^0.31.0" or
// "npm:@jsr/qumo__moq@^0.31.0", and whether declared is one. ParseManifest
// has checked that the name it is declared under is the package's own.
func jsrRange(declared string) (string, bool) {
	if version, ok := strings.CutPrefix(declared, jsrPrefix); ok {
		return version, true
	}
	aliased, ok := strings.CutPrefix(declared, npmPrefix)
	if !ok {
		return "", false
	}
	published, version := splitAlias(aliased)
	if _, isJSR := jsrOwnName(published); !isJSR {
		return "", false
	}
	return version, true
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
// declares it, as "jsr:" or as npm's alias, to the name npm.jsr.io publishes
// it under.
func (m Manifest) JSR() map[string]string {
	found := map[string]string{}
	for _, deps := range []map[string]string{m.DevDependencies, m.Dependencies} {
		for name, version := range deps {
			if _, ok := jsrRange(version); !ok {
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

// Reqs lists every dependency as "name@range", sorted. A JSR package is
// named as npm.jsr.io publishes it, however it is declared.
func (m Manifest) Reqs() []string {
	merged := map[string]string{}
	for name, version := range m.DevDependencies {
		merged[name] = version
	}
	for name, version := range m.Dependencies {
		merged[name] = version
	}
	if len(merged) == 0 {
		return nil
	}
	reqs := make([]string, 0, len(merged))
	for name, version := range merged {
		if jsr, ok := jsrRange(version); ok {
			if published, err := JSRName(name); err == nil {
				name, version = published, jsr
			}
		}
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
