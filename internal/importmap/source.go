package importmap

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/compat"
)

// compiledExts are the extensions of app files that are compiled. A plain .js
// is served and built as it is. Every import names its file with the
// extension, so these are never guessed.
var compiledExts = []string{".tsx", ".ts", ".jsx"}

// compiledFilter matches the files that are compiled, as an esbuild filter.
var compiledFilter = `\.(` + strings.ReplaceAll(strings.Join(compiledExts, "|"), ".", "") + `)$`

// Compiled reports whether a file with this extension is compiled, and so is
// built as a .js file.
func Compiled(ext string) bool { return slices.Contains(compiledExts, ext) }

var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	scriptTag   = regexp.MustCompile(`(?i)<script\b[^>]*>`)
	moduleTag   = regexp.MustCompile(`(?i)\btype\s*=\s*["']module["']`)
	srcAttr     = regexp.MustCompile(`(?i)\bsrc\s*=\s*["']/([^"'/][^"']*)["']`)
	anySrc      = regexp.MustCompile(`(?i)\bsrc\s*=`)
	scriptBody  = regexp.MustCompile(`(?is)(<script\b[^>]*>)(.*?)</script\s*>`)
)

// InlineModules are the code of the module scripts the page holds itself,
// with no src.
func InlineModules(page string) []string {
	var modules []string
	for _, m := range scriptBody.FindAllStringSubmatch(htmlComment.ReplaceAllString(page, ""), -1) {
		if moduleTag.MatchString(m[1]) && !anySrc.MatchString(m[1]) {
			modules = append(modules, m[2])
		}
	}
	return modules
}

// Entries lists the modules index.html loads itself: the root-relative src of
// its module scripts (PageEntries), on disk. The app's imports are followed
// from them.
func Entries(appDir string) ([]string, error) {
	page, err := os.ReadFile(filepath.Join(appDir, "index.html"))
	if err != nil {
		return nil, err
	}
	entries, err := PageEntries(page)
	if err != nil {
		return nil, err
	}
	for i, entry := range entries {
		entries[i] = filepath.Join(appDir, filepath.FromSlash(entry))
	}
	return entries, nil
}

// PageEntries lists the modules page, the app's index.html, loads itself:
// the root-relative src of its module scripts, relative to the app.
func PageEntries(page []byte) ([]string, error) {
	stripped := htmlComment.ReplaceAllString(string(page), "")
	var entries []string
	for _, tag := range scriptTag.FindAllString(stripped, -1) {
		src := srcAttr.FindStringSubmatch(tag)
		if src == nil || !moduleTag.MatchString(tag) {
			continue
		}
		if !filepath.IsLocal(src[1]) || path.Ext(src[1]) == "" {
			return nil, fmt.Errorf("index.html loads %q, which is not a file of the app", "/"+src[1])
		}
		if compat.IsTest(src[1]) {
			return nil, fmt.Errorf("index.html loads %q, which is a test: tests are not part of the app", "/"+src[1])
		}
		entries = append(entries, src[1])
	}
	if len(entries) == 0 {
		return nil, errors.New(`index.html has no <script type="module" src="/...">`)
	}
	return entries, nil
}
