package build

import (
	"maps"
	"slices"
	"strings"
)

// lazyChunks divides the lazy modules, those only an import() reaches, into
// chunks, by what g holds: orders, for each module an import() starts, the
// lazy modules it runs, in order; users, for each lazy module, the starts
// whose orders hold it; deps, what each lazy module imports of the others.
// It returns each chunk's modules, in the order they run, the chunks sorted
// by their first module; and, for each start, the chunks it runs, in the
// order they run.
//
// A start runs the chunks that hold its modules, and those they import, each
// whole, as a chain. A chunk's modules that are not quiet have the same
// users, the starts that run the chunk, so they are all run or none, when
// they would run unbundled; its quiet modules may have fewer, which then run
// for the others too, without effect. So a division keeps the order modules
// run in if, for each start, its chunks run nothing the start would not but
// quiet modules, and can be put in an order (valid finds it) where:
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
// where a chunk would import a chunk that imports it. Then mergeAcross
// merges chunks of different users, where a start would run few bytes it
// does not use.
func lazyChunks(g lazyGraph) ([][]string, map[string][]int) {
	d := &division{lazyGraph: g, of: map[string]int{}, ran: map[string]map[string]bool{}}
	orders, users := g.orders, g.users
	for start, order := range orders {
		d.ran[start] = map[string]bool{}
		for _, key := range order {
			d.ran[start][key] = true
		}
	}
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
	d.mergeAcross()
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
	lazyGraph
	// chunks are each chunk's modules, in the order they run, or none for one
	// merged into another.
	chunks [][]string
	// of is the chunk that holds each module.
	of map[string]int
	// ran is, for each start, the modules it runs unbundled.
	ran map[string]map[string]bool
}

// lazyGraph is what lazyChunks divides: see there.
type lazyGraph struct {
	orders, users, deps map[string][]string
	quiet               map[string]bool
	// sizes are the lazy modules' sizes, in bytes of compiled code.
	sizes map[string]int
	// packages are the packages each lazy module imports; loaded, for each
	// start, the packages that have run by the time it runs, its own and
	// the page's.
	packages map[string][]string
	loaded   map[string]map[string]bool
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
//
// A start runs the chunks of its modules, and the chunks those import. A
// chunk may hold quiet modules the start does not run unbundled, which
// mergeAcross puts there: they and the packages they import must not run
// anything the start would not, so such a module must be quiet, and import
// no package that has not run by then.
func (d *division) valid() (map[string][]int, bool) {
	runs := map[string][]int{}
	for start := range d.orders {
		chain, ok := d.chain(start)
		if !ok {
			return nil, false
		}
		runs[start] = chain
	}
	return runs, true
}

// chain is the order in which start runs its chunks, as valid finds it, and
// whether there is one.
func (d *division) chain(start string) ([]int, bool) {
	order := d.orders[start]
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
	var found []int // the chunks, as found
	for i, key := range order {
		c := d.of[key]
		if _, ok := firstAt[c]; !ok {
			firstAt[c] = i
			found = append(found, c)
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
	for i := 0; i < len(found); i++ {
		for _, key := range d.chunks[found[i]] {
			if d.ran[start][key] {
				continue
			}
			if !d.quiet[key] || slices.ContainsFunc(d.packages[key], func(p string) bool { return !d.loaded[start][p] }) {
				return nil, false // would run what the start does not
			}
			for _, dep := range d.deps[key] {
				dc := d.of[dep]
				if _, ok := firstAt[dc]; !ok {
					firstAt[dc] = len(order) + len(found)
					found = append(found, dc)
				}
				link(dc, found[i])
			}
		}
	}
	var ready, chain []int
	for _, c := range found {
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
	if len(chain) != len(found) {
		return nil, false // chunks that import each other
	}
	return chain, true
}

// wasteBound is the most bytes of compiled code mergeAcross lets a start run
// that it does not use.
const wasteBound = 4096

// mergeAcross merges chunks of different users, where some start runs both,
// as long as each start runs at most wasteBound bytes of modules it does not
// use, and the division stays valid: so a chunk of quiet modules may join
// one of other users, which then run those modules though they do not use
// them, which they cannot tell. A chunk that holds a module an import()
// starts stays as it is, for a chunk with users other than its start needs
// a file that only starts it.
//
// It merges first the two chunks most starts run both of, and of those the
// smallest, and goes on while any two may merge.
func (d *division) mergeAcross() {
	movable := func(c int) bool {
		return len(d.chunks[c]) > 0 && !slices.ContainsFunc(d.chunks[c], func(key string) bool { return d.orders[key] != nil })
	}
	runs, _ := d.valid()
	for {
		both := map[[2]int]int{} // how many starts run both chunks
		for _, chain := range runs {
			for i, a := range chain {
				for _, b := range chain[i+1:] {
					both[[2]int{min(a, b), max(a, b)}]++
				}
			}
		}
		pairs := slices.Collect(maps.Keys(both))
		pairs = slices.DeleteFunc(pairs, func(p [2]int) bool { return !movable(p[0]) || !movable(p[1]) })
		slices.SortFunc(pairs, func(p, q [2]int) int {
			if n := both[q] - both[p]; n != 0 {
				return n
			}
			if n := d.size(p[0]) + d.size(p[1]) - d.size(q[0]) - d.size(q[1]); n != 0 {
				return n
			}
			if p[0] != q[0] {
				return p[0] - q[0]
			}
			return p[1] - q[1]
		})
		merged := false
		for _, p := range pairs {
			if d.join(runs, p[0], p[1]) {
				merged = true
				break
			}
		}
		if !merged {
			return
		}
	}
}

// size is the size of chunk c's modules.
func (d *division) size(c int) int {
	n := 0
	for _, key := range d.chunks[c] {
		n += d.sizes[key]
	}
	return n
}

// waste is, for each start, the size of the modules it runs, by runs, that
// it does not use.
func (d *division) waste(runs map[string][]int) map[string]int {
	waste := map[string]int{}
	for start, chain := range runs {
		for _, c := range chain {
			for _, key := range d.chunks[c] {
				if !d.ran[start][key] {
					waste[start] += d.sizes[key]
				}
			}
		}
	}
	return waste
}

// join moves the modules of chunk b into chunk a if the division stays valid
// and each start runs at most wasteBound bytes it does not use, and reports
// whether it did, updating runs. a's modules then run each after those they
// import, and the modules of each that are not quiet in the order they did.
// Only the starts that run a or b run other chunks then.
func (d *division) join(runs map[string][]int, a, b int) bool {
	was, moved := d.chunks[a], d.chunks[b]
	joined := slices.Concat(was, moved)
	in := map[string]bool{}
	for _, key := range joined {
		in[key] = true
	}
	// Kahn's algorithm on the imports within the chunk, first the module
	// that comes first in a's, then b's, so that each side keeps its order
	// where the imports let it; valid checks the modules that are not quiet.
	waits := map[string]int{}
	after := map[string][]string{}
	for _, key := range joined {
		for _, dep := range d.deps[key] {
			if in[dep] {
				after[dep] = append(after[dep], key)
				waits[key]++
			}
		}
	}
	var sorted []string
	for len(sorted) < len(joined) {
		i := slices.IndexFunc(joined, func(key string) bool { return waits[key] == 0 && !slices.Contains(sorted, key) })
		sorted = append(sorted, joined[i])
		for _, key := range after[joined[i]] {
			waits[key]--
		}
	}
	d.chunks[a], d.chunks[b] = sorted, nil
	for _, key := range moved {
		d.of[key] = a
	}
	changed := map[string][]int{}
	ok := true
	for start, chain := range runs {
		if !slices.Contains(chain, a) && !slices.Contains(chain, b) {
			continue
		}
		if changed[start], ok = d.chain(start); !ok {
			break
		}
	}
	if ok && !slices.ContainsFunc(slices.Collect(maps.Values(d.waste(changed))), func(n int) bool { return n > wasteBound }) {
		maps.Copy(runs, changed)
		return true
	}
	d.chunks[a], d.chunks[b] = was, moved
	for _, key := range moved {
		d.of[key] = b
	}
	return false
}
