// Package experiment reads which experiments an app turns on, as Go's
// GOEXPERIMENT does: "udone": {"experiments": ["prerender"]} in its
// package.json. An experiment may change or go in any release; one that
// becomes what udone always does is on for every app, and naming it is
// then only worth a warning, as is naming one udone does not know.
package experiment

import (
	"fmt"
	"slices"
	"strings"
)

// Prerender writes each page's first render into the built HTML.
const Prerender = "prerender"

// known is every experiment udone has had: its name, and for one that is
// now always on, the version since which it is.
type known []struct{ name, always string }

// experiments is the table Read uses. An experiment that graduates stays,
// with the version, so that naming it warns rather than says it is unknown.
func experiments() known {
	return known{{name: Prerender}}
}

// Set is the experiments an app turns on.
type Set []string

// On reports whether the experiment name is on.
func (s Set) On(name string) bool { return slices.Contains(s, name) }

// Read reads the names the app's package.json lists. It returns the
// experiments that are on, and a warning for each name that is not one, or
// that names one udone now always does.
func Read(names []string) (Set, []string) {
	return experiments().read(names)
}

func (k known) read(names []string) (Set, []string) {
	var on Set
	var warnings []string
	for _, name := range names {
		i := slices.IndexFunc(k, func(e struct{ name, always string }) bool { return e.name == name })
		switch {
		case i < 0:
			warnings = append(warnings, fmt.Sprintf("udone.experiments: %q is not an experiment of this udone; it has %s", name, k.current()))
		case k[i].always != "":
			warnings = append(warnings, fmt.Sprintf("udone.experiments: %q is no longer needed: udone has done it for every app since %s; take it out of package.json", name, k[i].always))
		case !on.On(name):
			on = append(on, name)
		}
	}
	return on, warnings
}

// current lists the experiments that are still experiments.
func (k known) current() string {
	var names []string
	for _, e := range k {
		if e.always == "" {
			names = append(names, fmt.Sprintf("%q", e.name))
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
