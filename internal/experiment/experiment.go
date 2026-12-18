// Package experiment reads which experiments an app turns on, as Go's
// GOEXPERIMENT does: "udone": {"experiments": ["prerender"]} in its
// package.json. An experiment may change or go in any release; naming one
// udone does not know is only worth a warning.
package experiment

import (
	"fmt"
	"slices"
	"strings"
)

// Prerender writes each page's first render into the built HTML.
const Prerender = "prerender"

// experiments is every experiment this udone has.
func experiments() []string { return []string{Prerender} }

// retired is every experiment udone has come to do for every app, by name,
// with the version since which it does.
func retired() map[string]string { return map[string]string{"packages": "0.6.0"} }

// Set is the experiments an app turns on.
type Set []string

// On reports whether the experiment name is on.
func (s Set) On(name string) bool { return slices.Contains(s, name) }

// Read reads the names the app's package.json lists. It returns the
// experiments that are on, and a warning for each name that is not one.
func Read(names []string) (Set, []string) {
	var on Set
	var warnings []string
	for _, name := range names {
		switch since, ok := retired()[name]; {
		case ok:
			warnings = append(warnings, fmt.Sprintf("udone.experiments: %q is no experiment since udone %s, which does it for every app: remove it", name, since))
		case !slices.Contains(experiments(), name):
			warnings = append(warnings, fmt.Sprintf("udone.experiments: %q is not an experiment of this udone; it has %s", name, quoted(experiments())))
		case !on.On(name):
			on = append(on, name)
		}
	}
	return on, warnings
}

func quoted(names []string) string {
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = fmt.Sprintf("%q", name)
	}
	return strings.Join(out, ", ")
}
