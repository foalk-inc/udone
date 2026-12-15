// Package build writes an app as static files.
package build

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/viteenv"
)

// udone is where the output holds udone's own files, relative to it.
const udone = "@udone"

type compiler interface {
	Compile(ctx context.Context, name string, source []byte) (string, error)
}

type styleCompiler interface {
	Compile(ctx context.Context, file string, minify bool) ([]byte, error)
}

// Build writes the app as static files into outDir, for any static host and
// any base path: every URL it writes is relative. The packages are written
// into outDir too, minified, from the unpacked tree in pkgDir, and load
// through the production import map recorded in js.importmap.json, which
// Build only reads; it must have been made from the js.lock named lockID and
// with plugins. With CommonJS packages or barrels the output also holds the
// wrappers. What it minifies it keeps below cacheDir, unless that is empty,
// so that the next build of the same packages need not minify them again;
// so too what c compiles, if c has a CacheKey method, so that the next build
// compiles only the files that changed.
//
// c must compile for production, and CSS under src is minified here.
// styles compiles the style sheets that import Tailwind; it is nil without
// the tailwind plugin.
//
// It returns what the user should know of the build that did not stop it.
func Build(ctx context.Context, c compiler, styles styleCompiler, appDir, outDir, pkgDir, cacheDir, lockID string, plugins []string) (warnings []string, err error) {
	minifiedDir, pack := "", ""
	if cacheDir != "" {
		// The pack of one app, by its directory: builds of two apps at once
		// write two.
		sum := sha256.Sum256([]byte(appDir))
		minifiedDir, pack = filepath.Join(cacheDir, "minified"), filepath.Join(cacheDir, "compiled", hex.EncodeToString(sum[:8])+".pack")
	}
	version := esbuildVersion()
	cc := &cachedCompiler{c: c, pack: pack, esbuild: version}
	c = cc
	made, entries, err := builtRecord(appDir, lockID, plugins)
	if err != nil {
		return nil, err
	}
	// The packages are minified meanwhile: they need nothing of the bundle,
	// which leaves cores idle. Their errors come after the bundle's, as
	// they would if they were minified after it.
	var hosted *hostedPackages
	var hostErr error
	var minifying sync.WaitGroup
	minifying.Go(func() {
		hosted, hostErr = hostPackages(pkgDir, minifier{dir: minifiedDir, esbuild: version}, &made.Production)
	})
	defer minifying.Wait()
	// The bundle finds the packages the app imports, which spares a walk of
	// the app's modules to check the record, but for when it cannot tell, or
	// fails: then the walk's error comes first, as it would without the
	// bundle, and nothing is written before the record is checked.
	env, envErr := viteenv.New(plugins, appDir, "production")
	var scripts *bundled
	bundleErr := envErr
	if envErr == nil {
		scripts, bundleErr = bundle(ctx, c, env, appDir, outDir, entries)
	}
	if bundleErr != nil || !scripts.covers(&made.Production) {
		if err := walkedRecord(ctx, c, appDir, entries, made); err != nil {
			return nil, err
		}
	}
	cc.keep()
	if err := clearOut(appDir, outDir); err != nil {
		return nil, err
	}
	if bundleErr != nil {
		return nil, bundleErr
	}
	if err := scripts.write(outDir); err != nil {
		return nil, err
	}
	minifying.Wait()
	if hostErr != nil {
		return nil, hostErr
	}
	if err := hosted.write(outDir); err != nil {
		return nil, err
	}
	dir, packages := hosted.dir, hosted.made
	own, err := writeModules(outDir, dir, packages)
	if err != nil {
		return nil, err
	}
	packageURL := func(file string) string { return href(dir + file) }
	head, err := packages.Head(packageURL, own.url, "production")
	if err != nil {
		return nil, err
	}
	head += preloads(packageURL, scripts, packages, own)
	sheetOf := func(specifier string) (url, integrity string, ok bool) {
		file, integrity, ok := packages.Style(specifier)
		return packageURL(file), integrity, ok
	}
	app := os.DirFS(appDir)
	sheetImports := func(name string, css []byte) ([]byte, error) {
		return packages.Sheet(app, name, css, func(file string) string { return relativeURL(path.Dir(name), dir+file) })
	}
	sheets := sheetJoiner{appDir: appDir, pkgDir: pkgDir, dir: dir, made: &made.Production}
	var unjoined []string
	joinSheet := func(name string) ([]byte, error) {
		css, hoisted, err := sheets.join(name)
		if err != nil || hoisted == "" {
			return css, err
		}
		unjoined = append(unjoined, fmt.Sprintf("%s keeps its @imports, for joining them would move its @import of %q ahead of rules that come before it", name, hoisted))
		if css, err = os.ReadFile(filepath.Join(appDir, filepath.FromSlash(name))); err != nil {
			return nil, err
		}
		if css, err = sheetImports(name, css); err != nil {
			return nil, err
		}
		return minifiedSheet(name, css)
	}
	if err := copyApp(ctx, styles, env, appDir, outDir, head, scripts, sheetOf, sheetImports, joinSheet, sheets); err != nil {
		return nil, err
	}
	return append(env.Unset(), unjoined...), nil
}

// preloads declares up front the modules the page loads whatever it does: the
// file that joins the app's entries, if they are several, and the packages',
// which the record lists with their hashes, so that the browser need not find
// them one import at a time. That includes udone's own modules, the wrappers
// of barrels, and the CommonJS files, which hostPackages made modules; those
// the record lists to fetch. packageURL gives the URL of a package file. The
// page's own scripts need no preload.
func preloads(packageURL func(file string) string, scripts *bundled, made *importmap.Map, own ownModules) string {
	var b strings.Builder
	link := func(href, integrity string) {
		b.WriteString(`<link rel="modulepreload" href="` + html.EscapeString(href) + `"`)
		if integrity != "" {
			b.WriteString(` integrity="` + html.EscapeString(integrity) + `"`)
		}
		b.WriteString(">")
	}
	if !slices.Contains(slices.Collect(maps.Values(scripts.entries)), scripts.script) {
		link(href(scripts.script), "")
	}
	for _, specifier := range slices.Sorted(maps.Keys(made.Barrels)) {
		link(own.url(importmap.BarrelPath(specifier)), "")
	}
	for _, file := range made.Preload {
		link(packageURL(file), made.Integrity[file])
	}
	for _, file := range made.Fetch {
		link(packageURL(file), made.Integrity[file])
	}
	return b.String()
}

// builtName is the name, relative to the output, of the file at name below
// src: compiled files are written as .js.
func builtName(name string) string {
	if ext := path.Ext(name); strings.HasPrefix(name, "src/") && importmap.Compiled(ext) {
		return strings.TrimSuffix(name, ext) + ".js"
	}
	return name
}

// ownModules maps the path of each of udone's own modules below udone's
// files, such as importmap.BarrelPath, to the name it is written as.
type ownModules map[string]string

// url is the URL of the module at path, relative to the page.
func (o ownModules) url(path string) string {
	return href(udone + "/" + o[path])
}

// href is the URL, relative to the page, of the file at name, relative to
// the output.
func href(name string) string {
	return "./" + escapeAt(name)
}

// escapeAt writes each @ of a URL's path as %40, as a package's name and
// version and udone's own directory have one. A host may answer a path with
// @ by redirecting to the same path with %40, as Cloudflare's static assets
// do, and the browser then holds a module fetched through the redirect apart
// from the same module imported by its other URL: it runs twice, and React
// fails with two copies of itself. A URL with %40 is never redirected, and
// every host serves it the same file.
func escapeAt(p string) string {
	return strings.ReplaceAll(p, "@", "%40")
}

// writeModules writes udone's own modules: a module per style sheet a
// specifier names, which adds the sheet below dir to the page, and a wrapper
// per barrel. Like the app's scripts, each is named by its content,
// so that a host can keep it for good: a returning visit then revalidates
// index.html alone.
func writeModules(outDir, dir string, made *importmap.Map) (ownModules, error) {
	own := ownModules{}
	write := func(path, code string) error {
		own[path] = contentName(path, code)
		return writeFile(outDir, udone+"/"+own[path], code)
	}
	for _, specifier := range made.Styles {
		module := udone + "/" + importmap.StylePath(specifier)
		file, integrity, _ := made.Style(specifier) // one of Styles
		if err := write(importmap.StylePath(specifier), compat.StyleModule(relativeURL(path.Dir(module), dir+file), integrity)); err != nil {
			return nil, err
		}
	}
	for specifier, b := range made.Barrels {
		if err := write(importmap.BarrelPath(specifier), b.Module); err != nil {
			return nil, err
		}
	}
	return own, nil
}

// copyApp writes the app's files into outDir, but for the modules that bundle
// wrote into scripts, and inserts the import map into index.html. A
// plain .js is copied too, for a URL may name it.
//
// A style sheet under src is also written under a name that carries its
// content's hash, as src/style.1a2b3c4d.css, which index.html links to, so
// that a host can keep it for good; its own name still serves what imports
// it by that. index.html also links each style sheet the bundled modules
// import, so that the page is styled when it first shows; sheetOf gives the
// URL and integrity of a package's, by the specifier the app imports it by.
// A CSS module's @imports of packages' sheets are pointed at their files by
// sheetImports, as importmap.Map.Sheet does. A plain style sheet is what
// joinSheet gives for it: the sheet, minified, with the sheets it @imports
// joined in where that keeps their order.
//
// The @font-face rules of such a sheet, and of a package's sheet a bundled
// module imports, which sheets joins, are written to a sheet of their own when
// splitFaces can take them out, which the head preloads and the end of the
// body links: see faceLinks.
func copyApp(ctx context.Context, styles styleCompiler, env viteenv.Env, appDir, outDir, head string, scripts *bundled, sheetOf func(specifier string) (href, integrity string, ok bool), sheetImports func(name string, css []byte) ([]byte, error), joinSheet func(name string) ([]byte, error), sheets sheetJoiner) error {
	written := map[string]string{} // output file -> the app file it came from
	for entry := range scripts.entries {
		// bundle names the entry's file by its content, but the entry's
		// import.meta.url names where its module would be, as src/main.js, and
		// nothing else may be written there.
		written[filepath.Join(outDir, filepath.FromSlash(builtName(entry)))] = entry
	}
	hashed := maps.Clone(scripts.entries) // app file -> the file index.html links to
	var page []byte                       // index.html, written once every style sheet's name is known
	styleModules := map[string]bool{}     // style sheets a copied module imports
	faces := map[string]faceSheet{}       // sheet, as in scripts.styles -> the @font-face rules taken out of it
	app := os.DirFS(appDir)
	// The @font-face rules are taken out of the sheets of a page that shows
	// something before its scripts run, but for a sheet the page links under
	// a media condition.
	source, err := os.ReadFile(filepath.Join(appDir, "index.html"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	splits := staticContent(string(source))
	_, conditioned := linkedSheets(string(source))
	err = filepath.WalkDir(appDir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(appDir, name)
		if err != nil || rel == "." {
			return err
		}
		if skipped(rel) || name == outDir {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		target := filepath.Join(outDir, rel)
		if prior, ok := written[target]; ok {
			if prior == filepath.ToSlash(rel) {
				return nil // an entry, which bundle wrote
			}
			return fmt.Errorf("%s and %s both build to %s", prior, filepath.ToSlash(rel), filepath.ToSlash(filepath.Join(filepath.Dir(rel), filepath.Base(target))))
		}
		content, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		slashRel := filepath.ToSlash(rel)
		var linkedContent []byte // what the hashed name of a style sheet holds, if not content
		sheet := filepath.Ext(rel) == ".css" && strings.HasPrefix(slashRel, "src/")
		usesTailwind := false
		if sheet {
			if usesTailwind, err = tailwind.UsesFile(app, slashRel); err != nil {
				return err
			}
		}
		switch {
		case rel == "index.html":
			page = content
			return nil
		case sheet && compat.IsCSSModule(slashRel):
			if usesTailwind {
				return fmt.Errorf("%s: a CSS module that uses Tailwind is not supported", slashRel)
			}
			css, _, err := compat.CSSModule(appDir, slashRel, true)
			if err != nil {
				return err
			}
			if content, err = sheetImports(slashRel, []byte(css)); err != nil {
				return err
			}
		case usesTailwind:
			if styles == nil {
				return tailwind.NotEnabled(slashRel)
			}
			if content, err = styles.Compile(ctx, slashRel, true); err != nil {
				return err
			}
		case sheet:
			if content, err = joinSheet(slashRel); err != nil {
				return err
			}
			// The page links what is left; the sheet's own name, which a
			// module may import it by, serves all of it.
			if !splits || slices.Contains(conditioned, slashRel) {
				break
			}
			rest, faceRules := splitFaces(string(content))
			if faceRules != "" {
				faces[slashRel] = faceSheet{file: contentName(strings.TrimSuffix(slashRel, ".css")+".fonts.css", faceRules)}
				if err := writeFile(outDir, faces[slashRel].file, faceRules); err != nil {
					return err
				}
				linkedContent = []byte(rest)
			}
		case importmap.Compiled(filepath.Ext(rel)) && strings.HasPrefix(slashRel, "src/"):
			return nil // bundled
		case (filepath.Ext(rel) == ".js" || filepath.Ext(rel) == ".mjs") && strings.HasPrefix(slashRel, "src/"):
			// A plain module is copied, its imports pointed at the built
			// files, and import.meta.env written in if a plugin gives it.
			code, err := env.Module(slashRel, string(content))
			if err == nil {
				code, err = compat.Rewrite(appDir, slashRel, code, false)
			}
			if err == nil {
				content, err = relativeImports(appDir, slashRel, code, styleModules)
			}
			if err != nil {
				return fmt.Errorf("%s: %w", slashRel, err)
			}
		}
		written[target] = slashRel
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if filepath.Ext(rel) == ".css" && strings.HasPrefix(filepath.ToSlash(rel), "src/") {
			if linkedContent == nil {
				linkedContent = content
			}
			hashed[slashRel] = contentName(slashRel, string(linkedContent))
			if err := writeFile(outDir, hashed[slashRel], string(linkedContent)); err != nil {
				return err
			}
		}
		return os.WriteFile(target, content, 0o644)
	})
	if err != nil {
		return err
	}
	// What a copied module's import of a style sheet loads, as in dev.
	for _, sheet := range slices.Sorted(maps.Keys(styleModules)) {
		if _, ok := written[filepath.Join(outDir, filepath.FromSlash(sheet+".js"))]; ok {
			return fmt.Errorf("%s.js is what an import of %[1]s builds to; rename it", sheet)
		}
		code := compat.StyleModule("./"+path.Base(sheet), "")
		if compat.IsCSSModule(sheet) {
			_, classes, err := compat.CSSModule(appDir, sheet, false)
			if err != nil {
				return err
			}
			code = compat.CSSModuleScript(classes, path.Base(sheet))
		}
		if err := writeFile(outDir, sheet+".js", code); err != nil {
			return err
		}
	}
	if page == nil {
		return nil
	}
	linked, _ := linkedSheets(string(page))
	ordered := slices.Clone(linked) // the sheets the page links, in its order, as in scripts.styles
	for _, sheet := range scripts.styles {
		if specifier, ok := strings.CutPrefix(sheet, packageSheet); ok {
			href, integrity, ok := sheetOf(specifier)
			if !ok {
				return fmt.Errorf("the app imports %q, which js.importmap.json does not list as a style sheet; run udone tidy", specifier)
			}
			var rest faceSheet
			var split *faceSheet
			if splits {
				if rest, split, err = splitPackageSheet(sheets, outDir, specifier); err != nil {
					return err
				}
			}
			if split != nil {
				faces[sheet] = *split
				ordered = append(ordered, sheet)
				href, integrity = rest.href(), rest.integrity
			}
			if href != "" {
				head += `<link rel="stylesheet" href="` + html.EscapeString(href) + `" integrity="` + html.EscapeString(integrity) + `" crossorigin="anonymous">`
			}
			continue
		}
		if !slices.Contains(ordered, sheet) {
			ordered = append(ordered, sheet)
		}
		if !slices.Contains(linked, sheet) { // unless the page links it already
			built, ok := hashed[sheet]
			if !ok {
				built = sheet
			}
			head += `<link rel="stylesheet" href="` + html.EscapeString(href(built)) + `">`
		}
	}
	var faceSheets []faceSheet // the @font-face rules of the sheets the page links, in its order
	for _, sheet := range ordered {
		if face, ok := faces[sheet]; ok {
			faceSheets = append(faceSheets, face)
			head += `<link rel="preload" as="style"` + face.attributes() + `>`
		}
	}
	builtHTML, err := builtPage(string(page), head, hashed)
	if err != nil {
		return err
	}
	builtHTML = faceLinks(builtHTML, faceSheets)
	return os.WriteFile(filepath.Join(outDir, "index.html"), []byte(builtHTML), 0o644)
}

// builtRecord reads js.importmap.json and checks that it was made from the
// current js.lock and plugins. It returns the record and the app's entries.
func builtRecord(appDir, lockID string, plugins []string) (*importmap.Record, []string, error) {
	made, err := importmap.Read(filepath.Join(appDir, "js.importmap.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, errors.New("js.importmap.json is missing; run udone tidy")
	} else if err != nil {
		return nil, nil, err
	}
	if made.Lock != lockID {
		return nil, nil, errors.New("js.importmap.json was made from another js.lock; run udone tidy")
	}
	if !slices.Equal(made.Plugins, plugins) {
		return nil, nil, errors.New("js.importmap.json was made with other plugins; run udone tidy")
	}
	entries, err := importmap.Entries(appDir)
	if err != nil {
		return nil, nil, err
	}
	return &made, entries, nil
}

// walkedRecord checks that made covers every package the app's modules
// import from entries, and every name they import from a barrel.
func walkedRecord(ctx context.Context, c compiler, appDir string, entries []string, made *importmap.Record) error {
	app, err := importmap.WalkApp(ctx, c, appDir, entries)
	if err != nil {
		return err
	}
	var missing []string
	for specifier := range app.Imports {
		if _, ok := made.Production.Imports[specifier]; !ok {
			missing = append(missing, specifier)
		}
	}
	missing = append(missing, made.Production.Stale(app)...)
	if len(missing) > 0 {
		slices.Sort(missing)
		return fmt.Errorf("js.importmap.json does not cover %s; run udone tidy", strings.Join(missing, ", "))
	}
	return nil
}

// skipped reports whether rel, relative to the app, stays out of the output.
func skipped(rel string) bool {
	return compat.HiddenAppPath(filepath.ToSlash(rel))
}

// clearOut empties outDir when it is inside the app. One outside the app may
// hold files that are not a previous build, so it is only written over. A
// directory that holds the app is refused.
func clearOut(appDir, outDir string) error {
	// On different Windows volumes, Rel fails: neither holds the other.
	if rel, err := filepath.Rel(outDir, appDir); err == nil && (rel == "." || filepath.IsLocal(rel)) {
		return fmt.Errorf("-out %s contains the app; choose a directory of its own", outDir)
	}
	if inSrc, err := filepath.Rel(filepath.Join(appDir, "src"), outDir); err == nil && (inSrc == "." || filepath.IsLocal(inSrc)) {
		return fmt.Errorf("-out %s is inside src", outDir)
	}
	if inApp, err := filepath.Rel(appDir, outDir); err == nil && filepath.IsLocal(inApp) {
		if err := os.RemoveAll(outDir); err != nil {
			return err
		}
	}
	return os.MkdirAll(outDir, 0o755)
}

// Root-relative URLs in src and href attributes.
var rootURL = regexp.MustCompile(`\b(src|href)="/([^"/][^"]*)"`)

// builtPage inserts head and makes the page's own URLs relative, pointing
// those of hashed, the entries and style sheets, at the files named by their
// content.
func builtPage(page, head string, hashed map[string]string) (string, error) {
	if !strings.Contains(page, "<!-- importmap -->") {
		return "", errors.New(`index.html has no <!-- importmap --> marker; add <!-- importmap --> inside <head>, before any <script type="module">`)
	}
	page = rootURL.ReplaceAllStringFunc(page, func(attr string) string {
		m := rootURL.FindStringSubmatch(attr)
		built, ok := hashed[m[2]]
		if !ok {
			built = builtName(m[2])
		}
		return m[1] + `="` + href(built) + `"`
	})
	return strings.Replace(page, "<!-- importmap -->", head, 1), nil
}

var (
	htmlComments = regexp.MustCompile(`(?s)<!--.*?-->`)
	linkTag      = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	styleRelAttr = regexp.MustCompile(`(?i)\brel\s*=\s*["']stylesheet["']`)
	hrefAttr     = regexp.MustCompile(`(?i)\bhref\s*=\s*["']([^"']+)["']`)
	mediaAttr    = regexp.MustCompile(`(?i)\bmedia\s*=`)
)

// linkedSheets gives the style sheets the page links, in its order, by their
// names relative to the app, and those of them it links under a media
// condition, as media="print".
func linkedSheets(page string) (linked, conditioned []string) {
	stripped := htmlComments.ReplaceAllString(page, "")
	for _, tag := range linkTag.FindAllString(stripped, -1) {
		if !styleRelAttr.MatchString(tag) {
			continue
		}
		m := hrefAttr.FindStringSubmatch(tag)
		if m == nil {
			continue
		}
		href := strings.TrimPrefix(strings.TrimPrefix(m[1], "/"), "./")
		if href = path.Clean(href); !slices.Contains(linked, href) {
			linked = append(linked, href)
		}
		if mediaAttr.MatchString(tag) {
			conditioned = append(conditioned, href)
		}
	}
	return linked, conditioned
}

var (
	headEnd = regexp.MustCompile(`(?i)</head\s*>`)
	// unseen matches what a page has that shows nothing: an element whose
	// content is not shown, or a tag that holds the document's parts or
	// describes it.
	unseen = regexp.MustCompile(`(?is)<(script|style|template|title|noscript)\b.*?</(script|style|template|title|noscript)\s*>|</?(html|head|body|link|meta|base)\b[^>]*>`)
	// emptyElement matches an element with nothing in it, as the
	// <div id="root"></div> a script draws the app into.
	emptyElement = regexp.MustCompile(`(?is)<[a-z][a-z0-9-]*\b[^>]*>\s*</[a-z][a-z0-9-]*\s*>`)
)

// staticContent reports whether the page shows something of its own before
// its scripts have run, as a splash or a heading: text, or an element other
// than its scripts and the empty element they draw into, in its body. Then
// its first paint is worth having sooner, without waiting for the fonts'
// rules; a page that its scripts draw has nothing to show before them.
func staticContent(page string) bool {
	page = htmlComments.ReplaceAllString(page, "")
	if end := headEnd.FindStringIndex(page); end != nil {
		page = page[end[1]:]
	}
	page = unseen.ReplaceAllString(page, "")
	for {
		emptied := emptyElement.ReplaceAllString(page, "")
		if emptied == page {
			break
		}
		page = emptied
	}
	return strings.TrimSpace(page) != ""
}

// faceSheet is a sheet build writes: the @font-face rules taken out of a
// style sheet, or what is left of a package's.
type faceSheet struct {
	file string // relative to the output
	// integrity is the hash of what build wrote, for a package's sheet, whose
	// link carries it as the hosted sheet's did; an app's carries none.
	integrity string
}

// href is the URL of the sheet, relative to the page, or "" if there is none.
func (f faceSheet) href() string {
	if f.file == "" {
		return ""
	}
	return href(f.file)
}

// attributes are the href of the sheet's link and, with an integrity, the
// attributes that make the browser check it.
func (f faceSheet) attributes() string {
	a := ` href="` + html.EscapeString(f.href()) + `"`
	if f.integrity != "" {
		a += ` integrity="` + html.EscapeString(f.integrity) + `" crossorigin="anonymous"`
	}
	return a
}

// splitPackageSheet takes the @font-face rules out of the style sheet of a
// package that specifier names, as splitFaces takes them out of an app's,
// so that they need not hold up the page's first paint. The sheet is joined
// from the package tree, checked against the hash js.importmap.json records,
// and the two parts are written below udone's own files, as
// @udone/css/<specifier>, named by their content, with the hash of what was
// written for their links' integrity. faces is nil if no rule could be taken
// out, and then the page links the hosted sheet as before; rest names no file
// if all that is left is comments, which the faces' sheet holds too.
func splitPackageSheet(sheets sheetJoiner, outDir, specifier string) (rest faceSheet, faces *faceSheet, err error) {
	name := udone + "/css/" + specifier
	css, hoisted, err := sheets.joinPackage(specifier, name)
	if err != nil || hoisted != "" {
		return faceSheet{}, nil, err
	}
	left, faceRules := splitFaces(string(css))
	if faceRules == "" {
		return faceSheet{}, nil, nil
	}
	write := func(name, code string) (faceSheet, error) {
		file := contentName(name, code)
		return faceSheet{file: file, integrity: integrity([]byte(code))}, writeFile(outDir, file, code)
	}
	f, err := write(strings.TrimSuffix(name, ".css")+".fonts.css", faceRules)
	if err != nil {
		return faceSheet{}, nil, err
	}
	if strings.TrimSpace(cssComment.ReplaceAllString(left, "")) != "" {
		if rest, err = write(name, left); err != nil {
			return faceSheet{}, nil, err
		}
	}
	return rest, &f, nil
}

// bodyEnd finds the end tag of the page's body.
var bodyEnd = regexp.MustCompile(`(?i)</body\s*>`)

// faceLinks links each of sheets, the files of the @font-face rules taken out
// of the sheets the page links, at the end of the page's body, after what it
// shows, where the browser does not wait for it to paint as it does for a
// sheet the head links. The head preloads them, so that they arrive as soon as
// the head's sheets would have, and each face is ready to load as early as
// it was in them. The links need no script, so a Content-Security-Policy that
// allows no inline script or style lets them through.
func faceLinks(page string, sheets []faceSheet) string {
	var links strings.Builder
	for _, face := range sheets {
		links.WriteString(`<link rel="stylesheet"` + face.attributes() + `>`)
	}
	// Each comment is blanked, keeping the page's length, so that an end tag
	// in one is not taken for the body's.
	blanked := htmlComments.ReplaceAllStringFunc(page, func(comment string) string { return strings.Repeat(" ", len(comment)) })
	ends := bodyEnd.FindAllStringIndex(blanked, -1)
	if len(ends) == 0 {
		return page + links.String()
	}
	at := ends[len(ends)-1][0]
	return page[:at] + links.String() + page[at:]
}

// relativeImports points relative imports in a copied .js/.mjs module at the
// built files: an import of Counter.tsx must load Counter.js, and a synthetic
// style.css.js import records the style sheet to emit beside it.
func relativeImports(appDir, file, code string, styleModules map[string]bool) ([]byte, error) {
	dir := path.Dir(file)
	var mu sync.Mutex
	changed := false
	result := api.Build(api.BuildOptions{
		Stdin:         &api.StdinOptions{Contents: code, ResolveDir: filepath.Dir(filepath.Join(appDir, filepath.FromSlash(file))), Sourcefile: path.Base(file), Loader: api.LoaderJS},
		AbsWorkingDir: appDir,
		Bundle:        true, Write: false, TreeShaking: api.TreeShakingFalse,
		Platform: api.PlatformNeutral, Format: api.FormatESModule, Charset: api.CharsetUTF8,
		LogLevel: api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "relative-imports", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Kind == api.ResolveEntryPoint {
					return api.OnResolveResult{}, nil
				}
				specifier := args.Path
				if strings.HasPrefix(specifier, "./") || strings.HasPrefix(specifier, "../") {
					ext := path.Ext(specifier)
					switch {
					case ext == "":
						return api.OnResolveResult{}, fmt.Errorf("imports %q, which is not a file of the app", specifier)
					case importmap.Compiled(ext):
						specifier = strings.TrimSuffix(specifier, ext) + ".js"
						mu.Lock()
						changed = true
						mu.Unlock()
					case strings.HasSuffix(specifier, ".css.js"):
						rel := path.Join(dir, specifier)
						if _, err := os.Stat(filepath.Join(appDir, filepath.FromSlash(rel))); errors.Is(err, fs.ErrNotExist) {
							mu.Lock()
							styleModules[strings.TrimSuffix(rel, ".js")] = true
							mu.Unlock()
						}
					}
				}
				return api.OnResolveResult{Path: specifier, External: true}, nil
			})
		}}},
	})
	if len(result.Errors) > 0 {
		return nil, errors.New(result.Errors[0].Text)
	}
	if !changed {
		return []byte(code), nil
	}
	return result.OutputFiles[0].Contents, nil
}
