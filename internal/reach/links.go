package reach

import (
	"bytes"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/html"
)

// publicDir is where Vite serves files from at the root of the page. udone
// has no such directory: a file is served from where it is.
const publicDir = "public"

// Link is a URL by which index.html loads a file of the app, and the file.
type Link struct {
	URL, File string
}

// loadingTags are the elements whose src loads a file into the page.
var loadingTags = []string{"script", "img", "source", "audio", "video", "track", "embed", "input"}

// loadingRels are the rel values of a <link> whose href loads a file, as a
// style sheet or an icon does; others, such as canonical, name a page,
// which may be a route of the app.
var loadingRels = []string{
	"stylesheet", "icon", "shortcut", "apple-touch-icon", "apple-touch-icon-precomposed", "mask-icon",
	"manifest", "preload", "modulepreload",
}

// Loads returns the links by which the page loads files of the app: the src
// of the elements that load one, as <script> and <img>, and the href of a
// <link> that loads one, as a style sheet, an icon or a web app manifest.
// An <a>'s href is not one, as it may be a route of the app, and neither is
// a URL with a scheme or a host, which is another site's or the host's.
func Loads(page []byte) []Link {
	links, _ := loads(page)
	return links
}

// loads is Loads, and the files the page loads as module scripts, which
// build bundles.
func loads(page []byte) (found []Link, entries map[string]bool) {
	entries = map[string]bool{}
	add := func(u string) {
		if file, ok := Resolve("index.html", u); ok {
			found = append(found, Link{URL: strings.TrimSpace(u), File: file})
		}
	}
	// A copy: the lexer writes into what it reads.
	l := html.NewLexer(parse.NewInputBytes(bytes.Clone(page)))
	var tag, src, href, rel, typ string
	for {
		tt, _ := l.Next()
		switch tt {
		case html.ErrorToken:
			return found, entries
		case html.StartTagToken:
			tag, src, href, rel, typ = strings.ToLower(string(l.Text())), "", "", "", ""
		case html.AttributeToken:
			switch strings.ToLower(string(l.AttrKey())) {
			case "src":
				src = unquoteAttr(l.AttrVal())
			case "href":
				href = unquoteAttr(l.AttrVal())
			case "rel":
				rel = strings.ToLower(unquoteAttr(l.AttrVal()))
			case "type":
				typ = strings.ToLower(strings.TrimSpace(unquoteAttr(l.AttrVal())))
			}
		case html.StartTagCloseToken, html.StartTagVoidToken:
			switch {
			case src != "" && slices.Contains(loadingTags, tag):
				if file, ok := Resolve("index.html", src); ok && tag == "script" && typ == "module" {
					entries[file] = true
				}
				add(src)
			case href != "" && tag == "link" && slices.ContainsFunc(strings.Fields(rel), func(r string) bool { return slices.Contains(loadingRels, r) }):
				add(href)
			}
			tag = ""
		}
	}
}

// Missing is a link of index.html to a file that build will not write.
type Missing struct {
	Link
	// Misplaced is set when the app has the file where udone does not serve
	// it from, so the page certainly will not have it. Otherwise the file
	// may be one the host serves.
	Misplaced bool
	// Fix says what to do.
	Fix string
}

// String says which link it is, and what to do.
func (m Missing) String() string {
	return "index.html links " + m.URL + ", which " + m.Fix
}

// MissingLinks returns the links by which page, the app's index.html, loads
// a file that build will not write and dev does not serve: one the app does
// not have, has under Vite's public/, or has but keeps out of the page as
// udone and the tools before it read it, such as package.json; and a module
// under src that is compiled, as a .tsx, but is not one of the page's module
// scripts, which build bundles alone: it writes no .js of it.
func MissingLinks(app fs.FS, page []byte) []Missing {
	var missing []Missing
	seen := map[string]bool{}
	links, entries := loads(page)
	for _, link := range links {
		if seen[link.URL] {
			continue
		}
		seen[link.URL] = true
		info, err := fs.Stat(app, link.File)
		switch {
		case err == nil && info.Mode().IsRegular() && strings.HasPrefix(link.File, "src/") &&
			importmap.Compiled(path.Ext(link.File)) && !entries[link.File]:
			missing = append(missing, Missing{Link: link, Misplaced: true,
				Fix: "build bundles into the page's module scripts and does not write as a file of its own: " +
					"import it from a module, or load it with <script type=\"module\">"})
		case err == nil && info.Mode().IsRegular() && (!compat.HiddenAppPath(link.File) || WellKnown(link.File)):
		case err == nil && info.Mode().IsRegular():
			missing = append(missing, Missing{Link: link, Misplaced: true,
				Fix: "build leaves out and dev does not serve, as udone and the tools before it read it to build the app: link a copy under another name"})
		case isFile(app, path.Join(publicDir, link.File)):
			to := link.File + ", beside index.html"
			if path.Dir(link.File) != "." {
				to = link.File
			}
			missing = append(missing, Missing{Link: link, Misplaced: true,
				Fix: "is at " + path.Join(publicDir, link.File) + ": udone has no public/ directory and serves each file from where it is, so move it to " + to})
		default:
			missing = append(missing, Missing{Link: link,
				Fix: "the app does not have: add " + link.File + ", or fix the link; if your host serves it, there is nothing to do"})
		}
	}
	return missing
}

// isFile reports whether the app has a regular file at name.
func isFile(app fs.FS, name string) bool {
	info, err := fs.Stat(app, name)
	return err == nil && info.Mode().IsRegular()
}
