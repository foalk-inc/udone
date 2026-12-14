package build

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/localpkg"
	"github.com/foalk-inc/udone/internal/tailwind"
)

// byURL finds, in a module, the files it names by a URL relative to its own:
// new URL("./x.svg", import.meta.url) and import.meta.resolve("./x.svg").
// The URL is in the first group that matched.
var byURL = regexp.MustCompile(`new\s+URL\(\s*(?:"(\.{1,2}/[^"\\\n]*)"|'(\.{1,2}/[^'\\\n]*)')\s*,\s*import\.meta\.url\s*\)|import\.meta\.resolve\(\s*(?:"(\.{1,2}/[^"\\\n]*)"|'(\.{1,2}/[^'\\\n]*)')\s*\)`)

// namedByURL is the files that code, the compiled module of a local package
// named name, as compat.Name names it, names by a URL relative to its own, as
// byURL finds them, for copyApp to copy beside it. A module may name only
// files of its own package, which are not modules: build bundles a module,
// so it has no URL of its own.
func namedByURL(appDir string, packages []localpkg.Package, name, code string) ([]string, error) {
	var named []string
	for _, m := range byURL.FindAllStringSubmatch(code, -1) {
		written := ""
		for _, g := range m[1:] {
			if g != "" {
				written = g
				break
			}
		}
		file := written
		if i := strings.IndexAny(file, "?#"); i >= 0 {
			file = file[:i]
		}
		target := path.Join(path.Dir(name), file)
		if p, ok := packageOf(packages, name); !ok || !strings.HasPrefix(target, localpkg.Prefix+p.Name+"/") {
			return nil, fmt.Errorf("names %q, which is outside its package: a local package's module names its own files by URL", written)
		}
		info, err := os.Stat(compat.File(appDir, packages, target))
		switch {
		case err != nil || info.IsDir():
			return nil, fmt.Errorf("names %q, which is not a file", written)
		case module(target):
			return nil, fmt.Errorf("names %q by its URL, but a module of a local package is bundled, so it has none: import it", written)
		}
		named = append(named, target)
	}
	return named, nil
}

// packageOf is the local package of the file named name, as compat.Name
// names it.
func packageOf(packages []localpkg.Package, name string) (localpkg.Package, bool) {
	for _, p := range packages {
		if strings.HasPrefix(name, localpkg.Prefix+p.Name+"/") {
			return p, true
		}
	}
	return localpkg.Package{}, false
}

// localFiles writes into the output the files of the local packages that the
// page refers to, at their names below localpkg.Prefix, as dev serves them:
// the style sheets that the modules import, or that a sheet @imports, and
// the files that those sheets and the modules name by URL. Nothing else of a
// local package goes in: its modules are bundled into the app's.
//
// A style sheet is written as the app's are, minified, a CSS module
// compiled, and named by its content, its URLs of other local sheets
// pointed at their names; an asset is copied as it is.
type localFiles struct {
	appDir, outDir string
	packages       []localpkg.Package
	// hashed is copyApp's: the name a sheet is written under, by its own.
	hashed  map[string]string
	copied  map[string]bool
	writing map[string]bool // the sheets being written, which a cycle would reach again
}

func newLocalFiles(appDir, outDir string, hashed map[string]string) (*localFiles, error) {
	packages, err := localpkg.Read(appDir)
	if err != nil {
		return nil, err
	}
	return &localFiles{appDir: appDir, outDir: outDir, packages: packages, hashed: hashed, copied: map[string]bool{}, writing: map[string]bool{}}, nil
}

// sheet rewrites css, the style sheet named name, of the app or of a local
// package, whose output is in the same place, so that its URLs of local
// packages' files name them in the output, and writes those files.
func (l *localFiles) sheet(name string, css []byte) ([]byte, error) {
	return compat.LocalSheet(l.appDir, l.packages, name, css, func(target string) (string, error) {
		built := target
		if path.Ext(target) == ".css" {
			var err error
			if built, err = l.writeSheet(target); err != nil {
				return "", err
			}
		} else if err := l.copy(target); err != nil {
			return "", err
		}
		return relativeURL(path.Dir(name), built), nil
	})
}

// writeSheet writes the local package's style sheet named name, once, and
// returns the name it is written under, relative to the output.
func (l *localFiles) writeSheet(name string) (string, error) {
	if built, ok := l.hashed[name]; ok {
		return built, nil
	}
	if l.writing[name] {
		return "", fmt.Errorf("%s @imports itself, through the sheets it @imports", name)
	}
	l.writing[name] = true
	defer delete(l.writing, name)
	p, _ := packageOf(l.packages, name) // only local names come here
	rel := strings.TrimPrefix(name, localpkg.Prefix+p.Name+"/")
	if uses, err := tailwind.UsesFile(os.DirFS(p.Dir), rel); err != nil {
		return "", err
	} else if uses {
		return "", fmt.Errorf("%s: a local package's style sheet that uses Tailwind is not supported", name)
	}
	var css []byte
	if compat.IsCSSModule(name) {
		compiled, _, err := compat.CSSModule(l.appDir, name, true)
		if err != nil {
			return "", err
		}
		css = []byte(compiled)
	} else {
		var err error
		if css, err = os.ReadFile(filepath.Join(p.Dir, filepath.FromSlash(rel))); err != nil {
			return "", err
		}
	}
	css, err := l.sheet(name, css)
	if err != nil {
		return "", err
	}
	if !compat.IsCSSModule(name) {
		if css, err = minifySheet(name, css); err != nil {
			return "", err
		}
	}
	built := contentName(name, string(css))
	if err := writeFile(l.outDir, built, string(css)); err != nil {
		return "", err
	}
	l.hashed[name] = built
	return built, nil
}

// copy copies the local package's file named name into the output as it is.
func (l *localFiles) copy(name string) error {
	if l.copied[name] {
		return nil
	}
	if importmap.Compiled(path.Ext(name)) {
		return fmt.Errorf("%s is a module, which build bundles, not copies", name)
	}
	content, err := os.ReadFile(compat.File(l.appDir, l.packages, name))
	if err != nil {
		return err
	}
	l.copied[name] = true
	return writeFile(l.outDir, name, string(content))
}

// minifySheet minifies css, the style sheet named name.
func minifySheet(name string, css []byte) ([]byte, error) {
	minified := api.Transform(string(css), api.TransformOptions{
		Loader: api.LoaderCSS, Sourcefile: name,
		MinifyWhitespace: true, MinifySyntax: true,
	})
	if len(minified.Errors) > 0 {
		return nil, fmt.Errorf("%s: %s", name, minified.Errors[0].Text)
	}
	return minified.Code, nil
}
