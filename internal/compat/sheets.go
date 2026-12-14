package compat

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/localpkg"
)

// sheetImport finds the URL of each @import in a style sheet, in one of the
// groups: url("a"), url('a'), url(a), "a" or 'a'.
var sheetImport = regexp.MustCompile(`@import\s*(?:url\(\s*(?:"([^"]*)"|'([^']*)'|([^"'\s)]+))\s*\)|"([^"]*)"|'([^']*)')`)

// sheetURLToken finds the URL of each url() in a style sheet, in one of the
// groups: url("a"), url('a') or url(a).
var sheetURLToken = regexp.MustCompile(`\burl\(\s*(?:"([^"]*)"|'([^']*)'|([^"'\s)]+))\s*\)`)

// sheetComment is a comment in a style sheet.
var sheetComment = regexp.MustCompile(`(?s)/\*.*?\*/`)

// sheetRef is a URL that a style sheet refers to: by an @import, or by a
// url(). start and end are its bytes in the sheet, without quotes.
type sheetRef struct {
	start, end int
	imported   bool
}

// sheetRefs are the URLs in css, in order, but for those in comments.
func sheetRefs(css []byte) []sheetRef {
	// Comments blanked out, so that the offsets stay those of css.
	blank := sheetComment.ReplaceAllFunc(css, func(c []byte) []byte {
		return []byte(strings.Repeat(" ", len(c)))
	})
	var refs []sheetRef
	group := func(m []int) (int, int) {
		for g := 2; g < len(m); g += 2 {
			if m[g] >= 0 {
				return m[g], m[g+1]
			}
		}
		return -1, -1
	}
	imports := sheetImport.FindAllSubmatchIndex(blank, -1)
	for _, m := range imports {
		start, end := group(m)
		refs = append(refs, sheetRef{start: start, end: end, imported: true})
	}
	for _, m := range sheetURLToken.FindAllSubmatchIndex(blank, -1) {
		inImport := false
		for _, i := range imports {
			inImport = inImport || m[0] >= i[0] && m[1] <= i[1]
		}
		if !inImport {
			start, end := group(m)
			refs = append(refs, sheetRef{start: start, end: end})
		}
	}
	slices.SortFunc(refs, func(a, b sheetRef) int { return a.start - b.start }) // in order, for the rewrite
	return refs
}

// LocalSheet points each URL in css, the style sheet of the app or of a
// local package named name, as Name names it, that means a file of a local
// package at what url gives for that file, named as Name names it. A
// browser takes a URL relative to the sheet, so without that it would look
// for the file below the app's URL, where nothing serves it.
//
// A URL means a file of a local package when it leads into a local package's
// directory, or, in an @import, when it names a local package as a module
// would, such as "@acme/design/tokens.css", through what the package exports
// and no file beside the sheet has that name. A ?query or #fragment is kept.
// A local package's sheet refers only to its own files, and to other local
// packages' sheets by their names. The sheet is otherwise as written; one
// that refers to no file of a local package is returned as it is.
func LocalSheet(appDir string, packages []localpkg.Package, name string, css []byte, url func(target string) (string, error)) ([]byte, error) {
	var out []byte
	last := 0
	for _, ref := range sheetRefs(css) {
		written := string(css[ref.start:ref.end])
		target, suffix, ok, err := sheetTarget(appDir, packages, name, written, ref.imported)
		if err != nil {
			return nil, fmt.Errorf("%s %w", name, err)
		}
		if !ok {
			continue
		}
		u, err := url(target)
		if err != nil {
			return nil, err
		}
		out = append(append(out, css[last:ref.start]...), u+suffix...)
		last = ref.end
	}
	if out == nil {
		return css, nil
	}
	return append(out, css[last:]...), nil
}

// LocalSheetURL is the url for LocalSheet that points a URL at the file as dev
// serves it, relative to the sheet named name.
func LocalSheetURL(name string) func(target string) (string, error) {
	return func(target string) (string, error) {
		return relativeURL(path.Dir(name), target), nil
	}
}

// sheetTarget is the file of a local package, named as Name names it, that
// written, a URL the style sheet named name refers to, means, and the
// ?query or #fragment written after it. ok is false for a URL that means no
// file of a local package.
func sheetTarget(appDir string, packages []localpkg.Package, name, written string, imported bool) (target, suffix string, ok bool, err error) {
	verb := "refers to"
	if imported {
		verb = "imports"
	}
	file := written
	if i := strings.IndexAny(written, "?#"); i >= 0 {
		file, suffix = written[:i], written[i:]
	}
	if file == "" || strings.HasPrefix(file, "/") || strings.Contains(file, ":") {
		return "", "", false, nil // a URL of its own, as data: or https:
	}
	sheet := File(appDir, packages, name)
	from, _, fromLocal := localpkg.Holding(packages, sheet)
	onDisk := filepath.Join(filepath.Dir(sheet), filepath.FromSlash(file))
	byName := false
	if _, statErr := os.Stat(onDisk); imported && !strings.HasPrefix(file, ".") && errors.Is(statErr, os.ErrNotExist) {
		// As bundlers read a bare @import: a package, since no file beside
		// the sheet has that name.
		resolved, local, err := localpkg.Resolve(packages, file)
		if err != nil {
			return "", "", false, fmt.Errorf("%s %w", verb, err)
		}
		if !local {
			return "", "", false, nil // a package of npm
		}
		onDisk, byName = resolved, true
	}
	to, _, toLocal := localpkg.Holding(packages, onDisk)
	if fromLocal && !byName && (!toLocal || to.Name != from.Name) {
		return "", "", false, fmt.Errorf("%s %q, which is outside its package: a local package's style sheet refers to its own files, and imports other packages' sheets by their names", verb, written)
	}
	if !toLocal {
		return "", "", false, nil
	}
	if info, err := os.Stat(onDisk); err != nil || info.IsDir() {
		return "", "", false, fmt.Errorf("%s %q, which is not a file", verb, written)
	}
	if imported && filepath.Ext(onDisk) != ".css" {
		return "", "", false, fmt.Errorf("imports %q, which is not a style sheet", written)
	}
	target, _ = localpkg.Name(packages, onDisk)
	return target, suffix, true, nil
}
