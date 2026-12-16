package check

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/tailwind"

	"github.com/foalk-inc/udone/internal/tsgo/bundled"
	"github.com/foalk-inc/udone/internal/tsgo/compiler"
	"github.com/foalk-inc/udone/internal/tsgo/ls"
	"github.com/foalk-inc/udone/internal/tsgo/ls/lsconv"
	"github.com/foalk-inc/udone/internal/tsgo/lsp"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
)

// Serve runs TypeScript's language server for the app over in and out, as an
// editor starts it, until ctx is done or the editor ends it. It sees the app
// as Check does: the packages in the lock's tree, as the app's node_modules,
// and udone's options in place of the app's tsconfig.json, so the app needs
// no file for it. With c.Features, a hover over a feature of the web platform
// also shows its Baseline, as caniuse.com does, and a completion of one notes
// it when the feature is not yet widely available. The app's style sheets and
// index.html, which TypeScript does not read, get the same hover over their
// CSS and HTML. logs gets the server's own log.
func Serve(ctx context.Context, c Config, in io.Reader, out, logs io.Writer) error {
	app := filepath.ToSlash(c.AppDir)
	// The server looks for tsconfig.json; udone's stands in for the app's,
	// whose aliases it holds.
	fs, err := appFS(c, app, "tsconfig.json")
	if err != nil {
		return err
	}
	docs := &documents{
		app:      app,
		features: c.Features,
		tailwind: func(name string) bool {
			tracked, err := tailwind.TrackedSheets(os.DirFS(c.AppDir))
			return err == nil && tracked[name] // unreadable: read as plain CSS, for a hover alone
		},
		text: map[lsproto.DocumentUri]string{},
	}
	s := lsp.NewServer(&lsp.ServerOptions{
		In:                 lsp.ToReader(in),
		Out:                lsp.ToWriter(out),
		Err:                logs,
		Cwd:                app,
		FS:                 fs,
		DefaultLibraryPath: bundled.LibPath(),
		// No TypingsLocation and no NpmInstall: types come from the lock's
		// packages, never from npm at the editor's request.
		Hover: func(ctx context.Context, languageService *ls.LanguageService, params *lsproto.HoverParams) string {
			return featureHover(ctx, languageService, params, c.Features)
		},
		Completion: func(ctx context.Context, languageService *ls.LanguageService, params *lsproto.CompletionParams, items []*lsproto.CompletionItem) {
			if c.Features == nil {
				return
			}
			if file, pos, ok := languageService.FileAndPosition(params.TextDocument.Uri, params.Position); ok {
				featureCompletions(ctx, languageService.GetProgram(), file, pos, items, c.Features)
			}
		},
		Document: docs.handle,
	})
	docs.requirements = func(ctx context.Context) ([]baseline.Requirement, error) {
		// The server's own program, with what the editor has not saved.
		var program *compiler.Program
		if file, ok, err := sourceFile(c.AppDir); err != nil {
			return nil, err
		} else if ok {
			sess := s.Session()
			if sess == nil {
				return nil, errors.New("language server not initialized")
			}
			languageService, err := sess.GetLanguageService(ctx, lsconv.FileNameToDocumentURI(file))
			if err != nil {
				return nil, err
			}
			program = languageService.GetProgram()
		}
		uses, needed, err := appUses(ctx, program, c)
		if err != nil {
			return nil, err
		}
		return c.Features.Requirements(append(uses, needed...))
	}
	err = s.Run(ctx)
	// At the editor's exit the server stops its own work, as a cancellation;
	// so does the end of the editor's input. Neither is a failure.
	if ctx.Err() == nil && (errors.Is(err, context.Canceled) || errors.Is(err, io.EOF)) {
		return nil
	}
	return err
}

// featureHover is the Baseline of the feature of the web platform at the
// hover's position, as Markdown, or empty where there is none or no data.
func featureHover(ctx context.Context, languageService *ls.LanguageService, params *lsproto.HoverParams, d *baseline.Data) string {
	if d == nil {
		return ""
	}
	file, pos, ok := languageService.FileAndPosition(params.TextDocument.Uri, params.Position)
	if !ok {
		return ""
	}
	s, ok := featureAt(ctx, languageService.GetProgram(), file, pos, d)
	if !ok {
		return ""
	}
	return d.Hover(s)
}

// sourceFile is a module of the app's source under src, as a path with
// slashes, if it has one: any, for the program the language server holds
// for the app.
func sourceFile(appDir string) (string, bool, error) {
	root := filepath.Join(appDir, "src")
	var found string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			if path == root {
				return fs.SkipAll
			}
			return nil
		case err != nil:
			return err
		case path != root && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "node_modules"):
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		case entry.IsDir():
			return nil
		case strings.HasSuffix(strings.ToLower(entry.Name()), ".min.js"):
			return nil
		}
		switch filepath.Ext(path) {
		case ".ts", ".tsx", ".js", ".jsx", ".mts", ".mjs", ".cts", ".cjs":
			found = filepath.ToSlash(path)
			return fs.SkipAll
		}
		return nil
	})
	return found, found != "", err
}
