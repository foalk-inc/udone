package build

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
)

// hostedSheetNamespace holds, in a join, the style sheets of packages, by
// their file in the record.
const hostedSheetNamespace = "udone-hosted-sheet"

// sheetJoiner writes a plain style sheet of the app with the sheets it
// @imports joined into it, so that the page gets its style in one request
// rather than one more per @import, each found only once the sheet before it
// has arrived.
type sheetJoiner struct {
	appDir, pkgDir string
	// dir holds the packages' files, relative to the output and ending in /,
	// as hostPackages wrote them.
	dir string
	// made is the production map js.importmap.json records: its Styles name
	// the packages' sheets, and its Integrity their hashes.
	made *importmap.Map
}

// join gives the plain style sheet name of the app, slash-separated from its
// root, minified, with what it @imports joined in where the @import was, as
// esbuild bundles CSS: the app's own plain sheets, and the packages' sheets
// that a bare specifier names, as importmap.Map.Sheet finds them. An @import
// with conditions, such as layer(base) or screen, keeps them as rules around
// what it joined. A sheet that two @imports reach is joined once, at the last,
// which is where the cascade puts it.
//
// Each url() is rebased so that it still names what it named from the sheet
// it was written in: a font of a package is the file below dir, and an image
// of the app the one copied beside its sheet. So is an @import that is left
// as an @import: a sheet Tailwind compiles, a CSS module, or a file the record
// does not have.
//
// A package's sheet is read from the package tree and joined only if its
// bytes have the hash the record gives them, as hostPackages checks the files
// it hosts; comments such as /*! license */ are kept.
func (j sheetJoiner) join(name string) ([]byte, error) {
	app := os.DirFS(j.appDir)
	sheetDir := path.Dir(name)
	// rebased is url, which the file at from in the output names, as the
	// output's sheet name names it.
	rebased := func(from, url string) string {
		file, suffix := url, ""
		if i := strings.IndexAny(url, "?#"); i >= 0 {
			file, suffix = url[:i], url[i:]
		}
		return relativeURL(sheetDir, path.Join(path.Dir(from), file)) + suffix
	}
	plugin := api.Plugin{Name: "udone-join-sheets", Setup: func(b api.PluginBuild) {
		b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
			if args.Kind == api.ResolveEntryPoint {
				return api.OnResolveResult{}, nil
			}
			external := api.OnResolveResult{Path: args.Path, External: true}
			if absoluteURL(args.Path) {
				return external, nil
			}
			if args.Namespace == hostedSheetNamespace {
				// A file of the package, from its sheet in the record.
				if args.Kind == api.ResolveCSSImportRule && !strings.ContainsAny(args.Path, "?#") {
					file := path.Join(path.Dir(args.Importer), args.Path)
					if _, ok := j.made.Integrity[file]; ok && path.Ext(file) == ".css" {
						return api.OnResolveResult{Path: file, Namespace: hostedSheetNamespace}, nil
					}
				}
				external.Path = rebased(j.dir+args.Importer, args.Path)
				return external, nil
			}
			rel, err := filepath.Rel(j.appDir, args.Importer)
			if err != nil || !filepath.IsLocal(rel) {
				return external, nil
			}
			importer := filepath.ToSlash(rel)
			if args.Kind == api.ResolveCSSImportRule {
				if importmap.PackageImport(app, importer, args.Path) {
					file, _, ok := j.made.Style(args.Path)
					if !ok {
						return external, fmt.Errorf("%s imports %q, which js.importmap.json does not list as a style sheet; run udone tidy", importer, args.Path)
					}
					return api.OnResolveResult{Path: file, Namespace: hostedSheetNamespace}, nil
				}
				if local := path.Join(path.Dir(importer), args.Path); !strings.ContainsAny(args.Path, "?#") && fs.ValidPath(local) && importmap.PlainSheet(app, local) {
					return api.OnResolveResult{Path: filepath.Join(j.appDir, filepath.FromSlash(local))}, nil
				}
			}
			external.Path = rebased(importer, args.Path)
			return external, nil
		})
		b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: hostedSheetNamespace}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			css, err := j.packageSheet(args.Path)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			contents := string(css)
			return api.OnLoadResult{Contents: &contents, Loader: api.LoaderCSS}, nil
		})
	}}
	result := api.Build(api.BuildOptions{
		EntryPoints:   []string{filepath.Join(j.appDir, filepath.FromSlash(name))},
		AbsWorkingDir: j.appDir,
		Bundle:        true, Write: false,
		Loader:           map[string]api.Loader{".css": api.LoaderCSS},
		MinifyWhitespace: true, MinifySyntax: true,
		LegalComments: api.LegalCommentsInline,
		Charset:       api.CharsetUTF8,
		LogLevel:      api.LogLevelSilent,
		Plugins:       []api.Plugin{plugin},
	})
	if len(result.Errors) > 0 {
		e := result.Errors[0]
		if e.PluginName != "" {
			return nil, fmt.Errorf("%s", e.Text)
		}
		return nil, fmt.Errorf("%s: %s", name, e.Text)
	}
	return result.OutputFiles[0].Contents, nil
}

// packageSheet reads the package's style sheet file from the package tree
// and checks it against the hash the record gives it.
func (j sheetJoiner) packageSheet(file string) ([]byte, error) {
	treePath, err := importmap.TreePath(file)
	if err != nil {
		return nil, fmt.Errorf("package file %s: %w", file, err)
	}
	css, err := os.ReadFile(filepath.Join(j.pkgDir, filepath.FromSlash(treePath)))
	if err != nil {
		return nil, fmt.Errorf("package file %s: %w", file, err)
	}
	if integrity(css) != j.made.Integrity[file] {
		return nil, fmt.Errorf("%s in the cache does not match js.importmap.json; delete %s and build again", file, j.pkgDir)
	}
	return css, nil
}

// absoluteURL reports whether a style sheet's url names what it names from
// anywhere: a URL with a scheme, as data: or https:, a path from the root,
// or a fragment, as an SVG filter's url(#f).
func absoluteURL(url string) bool {
	return url == "" || strings.HasPrefix(url, "/") || strings.HasPrefix(url, "#") || strings.Contains(url, ":")
}
