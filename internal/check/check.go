// Package check type-checks an app with TypeScript's own compiler, embedded
// in udone, without a tsconfig.json, node_modules or any file of udone's in
// the app. The compiler sees the app through a file system of udone's: the
// app's node_modules is the lock's package tree in the cache, and its
// tsconfig.json is one udone makes in memory from what dev and build use.
package check

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/compat"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/viteenv"

	"github.com/foalk-inc/udone/internal/tsgo/ast"
	"github.com/foalk-inc/udone/internal/tsgo/bundled"
	"github.com/foalk-inc/udone/internal/tsgo/compiler"
	"github.com/foalk-inc/udone/internal/tsgo/diagnostics"
	"github.com/foalk-inc/udone/internal/tsgo/diagnosticwriter"
	"github.com/foalk-inc/udone/internal/tsgo/locale"
	"github.com/foalk-inc/udone/internal/tsgo/scanner"
	"github.com/foalk-inc/udone/internal/tsgo/tsoptions"
	"github.com/foalk-inc/udone/internal/tsgo/vfs"
	"github.com/foalk-inc/udone/internal/tsgo/vfs/osvfs"
)

// Config is what Check needs to know of the app.
type Config struct {
	AppDir string // absolute
	PkgDir string // the lock's package tree, laid out as node_modules is
	// JSXImportSource is the package whose jsx-runtime the app's JSX
	// compiles to, such as "react", or "@solidjs/web" for Solid's compiler,
	// or empty for none.
	JSXImportSource string
	// Aliases are the app's, as dev and build resolve them, with absolute
	// targets.
	Aliases map[string][]string
	// Locals are the directories of the app's local packages, absolute with
	// slashes: their modules import packages from PkgDir too.
	Locals  []string
	Plugins []string // the app's, which may load one package in place of another
	// JSR maps the name the app imports each JSR package by, such as
	// @qumo/moq, to the name of its package in PkgDir, @jsr/qumo__moq.
	JSR map[string]string
	// Features, when not nil, is what Check looks up the features of the web
	// platform the app uses in.
	Features *baseline.Data
}

// Result is what Check finds.
type Result struct {
	// Errors are one line per error, as "path:line:col: message", with paths
	// relative to the app.
	Errors []string
	// Uses are where the app's source uses a feature that Config.Features
	// knows, in order.
	Uses []baseline.Use
	// Needs are the features the app needs though its source does not use
	// them: import maps, and what Tailwind's output uses with the tailwind
	// plugin. They count for the browsers the app runs in, not against its
	// baseline: what udone and Tailwind need is not the app's to change.
	Needs []baseline.Use
}

// configName is where the tsconfig.json udone makes seems to be. Nothing is
// written there.
const configName = ".udone-check.tsconfig.json"

const envTypesName = ".udone-env.d.ts"

// Check type-checks the app and finds the features of the web platform it
// uses.
func Check(ctx context.Context, c Config) (Result, error) {
	program, errs, err := newProgram(c)
	if err != nil {
		return Result{}, err
	}
	r := Result{Errors: errs}
	app := filepath.ToSlash(c.AppDir)
	if program != nil {
		all := compiler.GetDiagnosticsOfAnyProgram(ctx, program, nil, false, program.GetBindDiagnostics, program.GetSemanticDiagnostics)
		r.Errors = format(app, compiler.SortAndDeduplicateDiagnostics(all))
		if c.Features != nil {
			r.Uses = features(ctx, program, app, c.Features)
		}
	}
	if c.Features != nil {
		uses, err := styleFeatures(c.AppDir, c.Features)
		if err != nil {
			return Result{}, err
		}
		r.Uses = append(r.Uses, uses...)
		baseline.Sort(r.Uses)
		if r.Needs, err = needs(c); err != nil {
			return Result{}, err
		}
	}
	return r, nil
}

// needs are the features the app needs though its source does not use them.
func needs(c Config) ([]baseline.Use, error) {
	uses, err := c.Features.Needs("udone's import map", importmap.Features...)
	if err != nil {
		return nil, err
	}
	if slices.Contains(c.Plugins, tailwind.Plugin) {
		tw, err := c.Features.Needs("the tailwind plugin", tailwind.Features...)
		if err != nil {
			return nil, err
		}
		uses = append(uses, tw...)
	}
	return uses, nil
}

// newProgram is the app's program, or nil with the errors of its options,
// or nil when the app has no source in src, which leaves nothing to check.
func newProgram(c Config) (*compiler.Program, []string, error) {
	app := filepath.ToSlash(c.AppDir)
	fs, err := appFS(c, app, configName)
	if err != nil {
		return nil, nil, err
	}
	host := compiler.NewCachedFSCompilerHost(app, fs, bundled.LibPath(), nil, nil, nil)
	config, diags := tsoptions.GetParsedCommandLineOfConfigFile(app+"/"+configName, nil, nil, host, nil)
	diags = slices.DeleteFunc(diags, func(d *ast.Diagnostic) bool {
		return d.Code() == diagnostics.No_inputs_were_found_in_config_file_0_Specified_include_paths_were_1_and_exclude_paths_were_2.Code()
	})
	if len(diags) > 0 {
		return nil, format(app, diags), nil
	}
	if !slices.ContainsFunc(config.FileNames(), func(f string) bool {
		return !strings.HasSuffix(f, "/"+envTypesName)
	}) {
		return nil, nil, nil
	}
	return compiler.NewProgram(compiler.ProgramOptions{Config: config, Host: host}), nil, nil
}

// appFS is the file system the compiler sees the app at app through, with
// udone's tsconfig.json for it at config, in the app.
func appFS(c Config, app, config string) (vfs.FS, error) {
	tsconfig, err := tsconfigFor(c, app)
	if err != nil {
		return nil, err
	}
	return bundled.WrapFS(&overlay{
		FS:     osvfs.FS(),
		app:    app,
		tree:   filepath.ToSlash(c.PkgDir),
		locals: c.Locals,
		jsr:    c.JSR,
		files: map[string]string{
			app + "/" + config:       tsconfig,
			app + "/" + envTypesName: envTypes(c.Plugins),
		},
	}), nil
}

func envTypes(plugins []string) string {
	var b strings.Builder
	b.WriteString("declare module \"*.css\";\n")
	for _, ext := range compat.AssetExts {
		b.WriteString("declare module \"*" + ext + "\" { const url: string; export default url; }\n")
	}
	if slices.Contains(plugins, viteenv.Plugin) {
		b.WriteString("interface ImportMetaEnv {\n\treadonly MODE: string;\n\treadonly DEV: boolean;\n\treadonly PROD: boolean;\n\treadonly SSR: boolean;\n\treadonly BASE_URL: string;\n\treadonly [key: string]: any;\n}\n")
		b.WriteString("interface ImportMeta {\n\treadonly env: ImportMetaEnv;\n}\n")
	}
	return b.String()
}

// tsconfigFor is the tsconfig.json for the app at app, as udone compiles it.
func tsconfigFor(c Config, app string) (string, error) {
	options := compilerOptions(c.JSXImportSource)
	paths := maps.Clone(c.Aliases)
	if slices.Contains(c.Plugins, importmap.PreactCompatPlugin) {
		if paths == nil {
			paths = map[string][]string{}
		}
		maps.Copy(paths, compatPaths(c, app))
	}
	if len(paths) > 0 {
		options["paths"] = paths
	}
	content, err := json.Marshal(map[string]any{"compilerOptions": options, "include": []string{"src", envTypesName}})
	return string(content), err
}

// compatPaths maps what preact/compat stands in for, as importmap.Aliased
// does for dev and build, to the types of preact/compat's entries. A path of
// tsconfig.json is a file, so each entry is mapped by itself: preact's
// exports are not read through it.
func compatPaths(c Config, app string) map[string][]string {
	exports := preactExports(c.PkgDir)
	paths := map[string][]string{}
	add := func(specifier string) {
		entry := "." + strings.TrimPrefix(importmap.Aliased(c.Plugins, specifier), "preact")
		if types, ok := exports[entry]; ok {
			paths[specifier] = []string{app + "/node_modules/preact/" + strings.TrimPrefix(types, "./")}
		}
	}
	for _, specifier := range []string{"react", "react-dom", "use-sync-external-store/shim", "use-sync-external-store/shim/index.js"} {
		add(specifier)
	}
	for entry := range exports {
		if sub, ok := strings.CutPrefix(entry, "./compat/"); ok {
			add("react/" + sub)
			add("react-dom/" + sub)
		}
	}
	return paths
}

// preactExports are the types of each entry preact's package.json exports,
// or none when preact is not in the tree.
func preactExports(pkgDir string) map[string]string {
	content, err := os.ReadFile(filepath.Join(pkgDir, "preact", "package.json"))
	if err != nil {
		return nil
	}
	var manifest struct {
		Exports map[string]json.RawMessage `json:"exports"`
	}
	if json.Unmarshal(content, &manifest) != nil {
		return nil
	}
	types := map[string]string{}
	for entry, target := range manifest.Exports {
		if t := typesOf(target); t != "" {
			types[entry] = t
		}
	}
	return types
}

// typesOf is the types file of an export's target: its "types" condition,
// or that of the condition it would be imported with.
func typesOf(target json.RawMessage) string {
	var conditions map[string]json.RawMessage
	if json.Unmarshal(target, &conditions) != nil {
		return ""
	}
	if raw, ok := conditions["types"]; ok {
		var types string
		if json.Unmarshal(raw, &types) == nil {
			return types
		}
		return typesOf(raw)
	}
	for _, condition := range []string{"browser", "import", "default"} {
		if raw, ok := conditions[condition]; ok {
			if types := typesOf(raw); types != "" {
				return types
			}
		}
	}
	return ""
}

// format writes diagnostics one a line, leaving out those of the packages,
// which the app cannot fix.
func format(app string, diags []*ast.Diagnostic) []string {
	var lines []string
	for _, d := range diags {
		message := diagnosticwriter.FlattenDiagnosticMessage(diagnosticwriter.WrapASTDiagnostic(d), " ", locale.Default)
		message = strings.Join(strings.Fields(message), " ")
		if d.File() == nil {
			lines = append(lines, message)
			continue
		}
		name := relAppPath(app, d.File().FileName())
		if name == "node_modules" || strings.HasPrefix(name, "node_modules/") || strings.Contains(name, "/node_modules/") {
			continue
		}
		line, character := scanner.GetECMALineAndUTF16CharacterOfPosition(d.File(), d.Pos())
		lines = append(lines, fmt.Sprintf("%s:%d:%d: %s", name, line+1, int(character)+1, message))
	}
	return lines
}

func relAppPath(app, file string) string {
	if rel, ok := strings.CutPrefix(file, app+"/"); ok {
		return rel
	}
	if (runtime.GOOS == "windows" || runtime.GOOS == "darwin") && len(file) > len(app) && file[len(app)] == '/' && strings.EqualFold(file[:len(app)], app) {
		return file[len(app)+1:]
	}
	// A local package's, beside the app.
	if rel, err := filepath.Rel(filepath.FromSlash(app), filepath.FromSlash(file)); err == nil {
		return filepath.ToSlash(rel)
	}
	return file
}

// compilerOptions are the options udone type-checks an app with, for udone
// check and the language server alike.
// jsxImportSource is the package whose jsx-runtime the app's JSX compiles to,
// such as "react", or "@solidjs/web" for Solid's compiler, or empty for none,
// where JSX compiles to calls of React.createElement or of a /** @jsx */
// pragma's function.
func compilerOptions(jsxImportSource string) map[string]any {
	options := map[string]any{
		"target":                     "esnext",
		"module":                     "esnext",
		"moduleResolution":           "bundler",
		"lib":                        []string{"esnext", "dom"},
		"types":                      []string{}, // only what the app imports
		"strict":                     true,
		"allowJs":                    true, // the app may be .js, or import some
		"allowImportingTsExtensions": true, // udone serves "./Counter.tsx" as written
		"isolatedModules":            true, // files are compiled one at a time
		"noEmit":                     true,
		"skipLibCheck":               true,
	}
	switch jsxImportSource {
	case "":
		options["jsx"] = "react"
	case "@solidjs/web":
		options["jsx"] = "preserve" // Solid's own compiler turns JSX into code
		options["jsxImportSource"] = jsxImportSource
	default:
		options["jsx"] = "react-jsx"
		options["jsxImportSource"] = jsxImportSource
	}
	return options
}
