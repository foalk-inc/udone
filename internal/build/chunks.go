package build

import (
	"maps"
	"slices"
	"strings"
)

// lazyChunks divides the lazy modules, those only an import() reaches, into
// chunks: orders holds, for each module an import() starts, the lazy modules
// it runs, in order; users, for each lazy module, the starts whose orders
// hold it; deps, what each lazy module imports of the others. It returns each
// chunk's modules, in the order they run, the chunks sorted by their first
// module; and, for each start, the chunks it runs, in the order they run.
//
// A chunk's modules have the same users, so they are all run or none. Each
// start runs its chunks as a chain, each chunk whole: so a division keeps the
// order modules run in if, for each start, its chunks can be put in an order
// (valid finds it) where:
//
//   - a chunk comes after each chunk that holds a module it imports, so that
//     its imports of other chunks, for bindings, name chunks that have run;
//   - concatenated, they run the modules that are not quiet in the order the
//     start runs them, each chunk's own in a row.
//
// Quiet modules may run anywhere after the modules they import and before
// those that import them, which the first point keeps. Whatever ran before,
// what a start runs then is its chain without the chunks that ran, which
// still meets both points: so the order is kept under any history.
//
// The division starts with each module a chunk of its own and merges the
// chunks of each set of users, in the order they run, wherever the result is
// still valid: so modules that are not quiet are cut where the starts run
// other modules between them that are not, and quiet modules cut nothing but
// where a chunk would import a chunk that imports it.
func lazyChunks(orders, users, deps map[string][]string, quiet map[string]bool) ([][]string, map[string][]int) {
	d := &division{orders: orders, users: users, deps: deps, quiet: quiet, of: map[string]int{}}
	groups := map[string][]string{}
	for key, us := range users {
		groups[strings.Join(us, "\x00")] = append(groups[strings.Join(us, "\x00")], key)
	}
	sigs := slices.Sorted(maps.Keys(groups))
	for _, sig := range sigs {
		keys := groups[sig]
		first := orders[users[keys[0]][0]]
		slices.SortFunc(keys, func(a, b string) int { return slices.Index(first, a) - slices.Index(first, b) })
		for _, key := range keys {
			d.of[key] = len(d.chunks)
			d.chunks = append(d.chunks, []string{key})
		}
	}
	for _, sig := range sigs {
		keys := groups[sig]
		// Each module's chunk with the one before's, then any two left.
		for i := 1; i < len(keys); i++ {
			d.merge(d.of[keys[i-1]], d.of[keys[i]])
		}
		for merged := true; merged; {
			merged = false
			for i, a := range keys {
				for _, b := range keys[i+1:] {
					if d.merge(d.of[a], d.of[b]) {
						merged = true
					}
				}
			}
		}
	}
	var chunks [][]string
	for _, c := range d.chunks {
		if len(c) > 0 {
			chunks = append(chunks, c)
		}
	}
	slices.SortFunc(chunks, func(a, b []string) int { return strings.Compare(a[0], b[0]) })
	for i, c := range chunks {
		for _, key := range c {
			d.of[key] = i
		}
	}
	d.chunks = chunks
	runs, _ := d.valid()
	return chunks, runs
}

// division is a division of the lazy modules into chunks, as lazyChunks
// makes it.
type division struct {
	orders, users, deps map[string][]string
	quiet               map[string]bool
	// chunks are each chunk's modules, in the order they run, or none for one
	// merged into another.
	chunks [][]string
	// of is the chunk that holds each module.
	of map[string]int
}

// merge moves the modules of chunk b into chunk a, of the same users, if the
// division stays valid, and reports whether it did. a's modules then run in
// the order their first user runs them.
func (d *division) merge(a, b int) bool {
	if a == b || len(d.chunks[a]) == 0 || len(d.chunks[b]) == 0 {
		return false
	}
	was, moved := d.chunks[a], d.chunks[b]
	first := d.orders[d.users[was[0]][0]]
	joined := append(slices.Clone(was), moved...)
	slices.SortFunc(joined, func(x, y string) int { return slices.Index(first, x) - slices.Index(first, y) })
	d.chunks[a], d.chunks[b] = joined, nil
	for _, key := range moved {
		d.of[key] = a
	}
	if _, ok := d.valid(); ok {
		return true
	}
	d.chunks[a], d.chunks[b] = was, moved
	for _, key := range moved {
		d.of[key] = b
	}
	return false
}

// valid reports whether the division keeps the order modules run in, as
// lazyChunks says, and gives, for each start, the order its chunks run in:
// among those free to run next, the one whose first module the start runs
// first.
func (d *division) valid() (map[string][]int, bool) {
	runs := map[string][]int{}
	for start, order := range d.orders {
		firstAt := map[int]int{}  // where each chunk's first module runs
		after := map[int][]int{}  // the chunks that must run after each
		waits := map[int]int{}    // how many chunks each waits for
		edge := map[[2]int]bool{} // edges found
		position := map[int]int{} // in each chunk, the last of its modules run that is not quiet
		var loud []int            // the chunks of the modules that are not quiet, as they run
		link := func(from, to int) {
			if from != to && !edge[[2]int{from, to}] {
				edge[[2]int{from, to}] = true
				after[from] = append(after[from], to)
				waits[to]++
			}
		}
		for i, key := range order {
			c := d.of[key]
			if _, ok := firstAt[c]; !ok {
				firstAt[c] = i
			}
			for _, dep := range d.deps[key] {
				if dc, ok := d.of[dep]; ok {
					link(dc, c)
				}
			}
			if d.quiet[key] {
				continue
			}
			at := slices.Index(d.chunks[c], key)
			if last, ok := position[c]; ok && (at < last || loud[len(loud)-1] != c) {
				return nil, false // out of the chunk's order, or not in a row
			}
			position[c] = at
			if len(loud) > 0 && loud[len(loud)-1] != c {
				link(loud[len(loud)-1], c)
			}
			if len(loud) == 0 || loud[len(loud)-1] != c {
				loud = append(loud, c)
			}
		}
		var ready, chain []int
		for c := range firstAt {
			if waits[c] == 0 {
				ready = append(ready, c)
			}
		}
		for len(ready) > 0 {
			next := slices.MinFunc(ready, func(a, b int) int { return firstAt[a] - firstAt[b] })
			ready = slices.DeleteFunc(ready, func(c int) bool { return c == next })
			chain = append(chain, next)
			for _, c := range after[next] {
				if waits[c]--; waits[c] == 0 {
					ready = append(ready, c)
				}
			}
		}
		if len(chain) != len(firstAt) {
			return nil, false // chunks that import each other
		}
		runs[start] = chain
	}
	return runs, true
}
