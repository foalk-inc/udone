// Package appenv is what udone tells udonels of an app, as JSON: udone
// resolves the app and fetches its packages, and udonels type-checks it and
// serves it to editors without resolving anything itself, as gopls takes
// packages from go list. udone env prints it, and udone check and dev pass it
// on udonels's standard input.
package appenv

import (
	"encoding/json"
	"fmt"
	"io"
)

// Version is that of Env's shape. udonels refuses another, so that a udone
// and a udonels that disagree on it say so instead of checking wrongly.
const Version = 1

// Env is an app as udone resolves it.
type Env struct {
	Version int    `json:"version"`
	App     string `json:"app"` // absolute, with slashes
	// Packages is the lock's package tree in the cache, laid out as
	// node_modules is, with the packages of their types.
	Packages string `json:"packages"`
	// JSXImportSource is the package that gives the app's JSX its types, from
	// its runtime plugin, or empty for none.
	JSXImportSource string `json:"jsxImportSource,omitempty"`
	// Aliases are the app's, from its tsconfig.json, with absolute targets,
	// and the names of its local packages, mapped to the files they export.
	Aliases map[string][]string `json:"aliases,omitempty"`
	// Locals are the directories of the app's local packages, absolute,
	// with slashes: their modules import packages as the app's do.
	Locals  []string `json:"locals,omitempty"`
	Plugins []string `json:"plugins,omitempty"` // the app's, which may load one package in place of another
	// JSR maps the name the app imports each JSR package by, such as
	// @qumo/moq, to the name of its package in Packages, @jsr/qumo__moq.
	JSR map[string]string `json:"jsr,omitempty"`
	// WebFeatures is web-features' data.json, in the cache, when it was asked
	// for, or empty.
	WebFeatures string `json:"webFeatures,omitempty"`
}

// Read reads an Env as udone writes it.
func Read(r io.Reader) (Env, error) {
	var e Env
	if err := json.NewDecoder(r).Decode(&e); err != nil {
		return Env{}, fmt.Errorf("reading what udone says of the app: %w", err)
	}
	if e.Version != Version {
		return Env{}, fmt.Errorf("udone describes the app in version %d, and this udonels reads version %d: install the udonels of the same release", e.Version, Version)
	}
	return e, nil
}

// Write writes e for udonels.
func Write(w io.Writer, e Env) error {
	e.Version = Version
	return json.NewEncoder(w).Encode(e)
}
