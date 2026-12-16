// Command combine merges the reports of several replicas of the Bench
// workflow, each run on its own runner, into one report per benchmark of the
// same shape, which is what the Benchmarks pages are made from.
//
// Every number that differs across the replicas becomes their median, with
// its range, [min, max], beside it under the same key with "Range" added:
// a median of each run's median, and a median of each run's change, not one
// computed again from the combined medians. Sizes, counts and settings should
// not differ and are warned of when they do. Rows are matched by the strings
// and booleans that name them (tool, edit, protocol, ...); samples are put
// together; loads left out as stalled are added up. The browser and the
// versions of the tools should be the same in every replica: when one
// differs, as when runner images roll out, replica 1's is kept with a
// warning. Of dates the latest is kept. Anything else, such as the commit,
// must be the same in every replica. The report gets a
// "replicas" list, each replica's replica.json, if it has one.
//
//	go run ./bench/combine -out combined bench-1 bench-2 bench-3
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// replicaFile describes a replica (its run and attempt), and is no report.
const replicaFile = "replica.json"

func main() {
	out := flag.String("out", "", "write the combined reports into this directory; name the replicas' directories after the flags")
	flag.Parse()
	if *out == "" || flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	warnings, err := run(*out, flag.Args())
	for _, w := range warnings {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			fmt.Fprintf(os.Stderr, "::warning title=bench combine::%s\n", w)
			continue
		}
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	if err != nil {
		log.Fatal(err)
	}
}

// run combines the reports in dirs, one directory per replica, into out.
func run(out string, dirs []string) ([]string, error) {
	names, err := reports(dirs)
	if err != nil {
		return nil, err
	}
	replicas := &node{array: true, items: []*node{}}
	for _, dir := range dirs {
		r, err := readReplica(dir)
		if err != nil {
			return nil, err
		}
		replicas.items = append(replicas.items, r)
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	c := &combiner{}
	for _, name := range names {
		vs := make([]*node, len(dirs))
		for i, dir := range dirs {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return c.warnings, err
			}
			if vs[i], err = parse(data); err != nil {
				return c.warnings, fmt.Errorf("%s: %w", filepath.Join(dir, name), err)
			}
		}
		combined, err := c.combine(name, "", vs)
		if err != nil {
			return c.warnings, err
		}
		if !combined.isObject() {
			return c.warnings, fmt.Errorf("%s: not an object", name)
		}
		combined.set("replicas", replicas)
		data, err := combined.encode()
		if err != nil {
			return c.warnings, err
		}
		if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
			return c.warnings, err
		}
	}
	return c.warnings, nil
}

// reports lists the reports of the replicas, which must all have the same.
func reports(dirs []string) ([]string, error) {
	var names []string
	for i, dir := range dirs {
		found, err := filepath.Glob(filepath.Join(dir, "*.json"))
		if err != nil {
			return nil, err
		}
		var these []string
		for _, f := range found {
			if base := filepath.Base(f); base != replicaFile {
				these = append(these, base)
			}
		}
		slices.Sort(these)
		if len(these) == 0 {
			return nil, fmt.Errorf("%s: no reports", dir)
		}
		if i == 0 {
			names = these
			continue
		}
		if !slices.Equal(these, names) {
			return nil, fmt.Errorf("%s has %s but %s has %s", dirs[0], strings.Join(names, ", "), dir, strings.Join(these, ", "))
		}
	}
	return names, nil
}

// readReplica is what dir's replica.json says of it, or its name.
func readReplica(dir string) (*node, error) {
	data, err := os.ReadFile(filepath.Join(dir, replicaFile))
	if errors.Is(err, os.ErrNotExist) {
		r := object()
		r.set("dir", &node{scalar: filepath.Base(dir)})
		return r, nil
	}
	if err != nil {
		return nil, err
	}
	r, err := parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(dir, replicaFile), err)
	}
	return r, nil
}
