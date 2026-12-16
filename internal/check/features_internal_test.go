package check

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
	"github.com/foalk-inc/udone/internal/tsgo/vfs"
	"github.com/foalk-inc/udone/internal/tsgo/vfs/osvfs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testFeatures(tb testing.TB, featuresJSON string) *baseline.Data {
	tb.Helper()
	d, err := baseline.Parse([]byte(`{
  "browsers": {
    "chrome": {"name": "Chrome"}, "chrome_android": {"name": "Chrome Android"}, "edge": {"name": "Edge"},
    "firefox": {"name": "Firefox"}, "firefox_android": {"name": "Firefox for Android"},
    "safari": {"name": "Safari"}, "safari_ios": {"name": "Safari on iOS"}
  },
  "features": ` + featuresJSON + `}`))
	require.NoError(tb, err)
	return d
}

func TestFeatureAt(t *testing.T) {
	const main = "const n = [1].at(0);\ndocument.startViewTransition();\nlet o: ResizeObserver | undefined;\nconsole.info(n, o);\nrequestIdleCallback(() => {});\nexport {};"
	tests := map[string]struct {
		at   string // the text at whose start, plus offset, the editor hovers
		off  int
		want string // the key, or empty for none
	}{
		"a method, at its start":    {at: "at(0)", want: "javascript.builtins.Array.at"},
		"a method, inside it":       {at: "startViewTransition", off: 5, want: "api.Document.startViewTransition"},
		"its object, not a feature": {at: "document", off: 2},
		"a type":                    {at: "ResizeObserver", off: 1},
		"a literal":                 {at: "0)", off: 0},
		"a global of window alone":  {at: "requestIdleCallback", want: "api.Window.requestIdleCallback"},
		// As TypeScript's own hover, whose text this follows: an editor
		// asks for the character after a name too.
		"just after a method": {at: "(0)", want: "javascript.builtins.Array.at"},
	}
	app := apptest.App(t, map[string]string{"src/main.ts": main})
	program, errs, err := newProgram(Config{AppDir: app, PkgDir: t.TempDir()})
	require.NoError(t, err)
	require.Empty(t, errs)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.ts")))
	require.NotNil(t, file)
	d := testFeatures(t, `{
    "api.Document.startViewTransition": {"kind": "feature", "name": "api.Document.startViewTransition", "status": {"by_compat_key": {"api.Document.startViewTransition": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "javascript.builtins.Array.at": {"kind": "feature", "name": "javascript.builtins.Array.at", "status": {"by_compat_key": {"javascript.builtins.Array.at": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.Window.requestIdleCallback": {"kind": "feature", "name": "api.Window.requestIdleCallback", "status": {"by_compat_key": {"api.Window.requestIdleCallback": {"baseline": "high", "support": {"chrome": "1"}}}}}
  }`)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pos := strings.Index(main, tt.at) + tt.off

			got, ok := featureAt(t.Context(), program, file, pos, d)

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Key)
		})
	}
}

func TestFeatureAt_JSXFractionalDimension(t *testing.T) {
	const main = `export const Box = () => <div style={{ width: "0.25turn" }} />;`
	app := apptest.App(t, map[string]string{
		"tsconfig.json": `{"compilerOptions":{"jsx":"preserve"}}`,
		"src/main.tsx":  main,
	})
	program, _, err := newProgram(Config{AppDir: app, PkgDir: t.TempDir()})
	require.NoError(t, err)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.tsx")))
	require.NotNil(t, file)
	d := testFeatures(t, `{
    "css.types.angle.turn": {"kind": "feature", "name": "turn", "status": {"by_compat_key": {"css.types.angle.turn": {"baseline": "high", "support": {"chrome": "1"}}}}}
  }`)

	got, ok := featureAt(t.Context(), program, file, strings.Index(main, "turn"), d)

	require.True(t, ok)
	assert.Equal(t, "css.types.angle.turn", got.Key)
}

func TestOverlay_EmptyTree(t *testing.T) {
	app := filepath.ToSlash(apptest.App(t, map[string]string{
		"node_modules/pkg/index.js": `export const x = 1;`,
	}))
	o := &overlay{FS: osvfs.FS(), app: app, tree: ""}

	assert.False(t, o.FileExists(app+"/node_modules/pkg/index.js"))
	_, ok := o.ReadFile(app + "/node_modules/pkg/index.js")
	assert.False(t, ok)
	assert.False(t, o.DirectoryExists(app+"/node_modules"))
	assert.Nil(t, o.Stat(app+"/node_modules"))
	assert.Empty(t, o.GetAccessibleEntries(app+"/node_modules"))
	err := o.WalkDir(app+"/node_modules", func(_ string, _ vfs.DirEntry, walkErr error) error { return walkErr })
	assert.Error(t, err)
	assert.NoError(t, o.WalkDir(app+"/node_modules", func(string, vfs.DirEntry, error) error { return fs.SkipDir }))
	assert.NoError(t, o.WalkDir(app+"/node_modules", func(string, vfs.DirEntry, error) error { return fs.SkipAll }))
	assert.Equal(t, app+"/node_modules/pkg/index.js", o.Realpath(app+"/node_modules/pkg/index.js"))
}

func TestSourceFile_SkipsHiddenAndMinJS(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"src/.cache/gen.ts":       `export const a = 1;`,
		"src/.hidden.ts":          `export const b = 1;`,
		"src/node_modules/pkg.js": `export const c = 1;`,
		"src/vendor.min.js":       `export const d = 1;`,
		"src/main.ts":             `export const e = 1;`,
	})

	got, ok, err := sourceFile(app)

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, filepath.ToSlash(filepath.Join(app, "src", "main.ts")), got)
}

func TestOffset_CRLF(t *testing.T) {
	assert.Equal(t, 1, offset("a\r\nb\r\n", 0, 10))
	got := applyChange("a\r\nb\r\n", lsproto.TextDocumentContentChangePartialOrWholeDocument{
		Partial: &lsproto.TextDocumentContentChangePartial{
			Range: lsproto.Range{
				Start: lsproto.Position{Line: 0, Character: 0},
				End:   lsproto.Position{Line: 0, Character: 10},
			},
			Text: "x",
		},
	})
	assert.Equal(t, "x\r\nb\r\n", got)
}

func TestFeatureAt_Style(t *testing.T) {
	const main = "export const a = <div style={{ containerType: \"inline-size\", \"color\": \"light-dark(#000, #fff)\", zIndex: 1 }} title=\"display: grid\" />;"
	tests := map[string]struct {
		at   string // the text at whose start, plus offset, the editor hovers
		off  int
		want string // the key, or empty for none
	}{
		"a property, as React names it": {at: "containerType", off: 4, want: "css.properties.container-type"},
		"just after a property":         {at: ": \"inline", want: "css.properties.container-type"},
		"a keyword of its value":        {at: "inline-size", off: 7, want: "css.properties.container-type.inline-size"},
		"a property named by a string":  {at: "color\"", want: "css.properties.color"},
		"a function of a value":         {at: "light-dark", off: 3, want: "css.types.color.light-dark"},
		"an argument of the function":   {at: "#fff", off: 1},
		"a property no feature names":   {at: "zIndex", off: 1},
		"another attribute":             {at: "display: grid", off: 1},
	}
	tree := apptest.App(t, map[string]string{
		"ui/package.json": `{"name":"ui","exports":{"./jsx-runtime":{"types":"./jsx-runtime.d.ts"},"./jsx-dev-runtime":{"types":"./jsx-runtime.d.ts"}}}`,
		"ui/jsx-runtime.d.ts": `export namespace JSX { interface IntrinsicElements { div: { style?: string | Record<string, string | number>; title?: string } } type Element = unknown }
export declare function jsx(type: unknown, props: unknown): JSX.Element;
export declare function jsxs(type: unknown, props: unknown): JSX.Element;`,
	})
	app := apptest.App(t, map[string]string{"src/main.tsx": main})
	program, errs, err := newProgram(Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui"})
	require.NoError(t, err)
	require.Empty(t, errs)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.tsx")))
	require.NotNil(t, file)
	d := testFeatures(t, `{
    "css.properties.container-type": {"kind": "feature", "name": "container-type", "status": {"by_compat_key": {"css.properties.container-type": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.container-type.inline-size": {"kind": "feature", "name": "inline-size", "status": {"by_compat_key": {"css.properties.container-type.inline-size": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.color": {"kind": "feature", "name": "color", "status": {"by_compat_key": {"css.properties.color": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.color.light-dark": {"kind": "feature", "name": "light-dark", "status": {"by_compat_key": {"css.types.color.light-dark": {"baseline": "high", "support": {"chrome": "1"}}}}}
  }`)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pos := strings.Index(main, tt.at) + tt.off

			got, ok := featureAt(t.Context(), program, file, pos, d)

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Key)
		})
	}
}

func TestFeatureAt_HTMLInJSX(t *testing.T) {
	const main = `export const a = <dialog popover hidden="until-found" title="dialog"><p>dialog</p></dialog>;`
	tests := map[string]struct {
		at   string // the text at whose start, plus offset, the editor hovers
		off  int
		want string // the key, or empty for none
	}{
		"an element":                   {at: "dialog popover", off: 2, want: "html.elements.dialog"},
		"just after an element's name": {at: " popover", want: "html.elements.dialog"},
		"a global attribute":           {at: "popover", off: 3, want: "html.global_attributes.popover"},
		"a keyword of its value":       {at: "until-found", off: 6, want: "html.global_attributes.hidden.until-found"},
		"a value no feature names":     {at: `dialog">`, off: 2},
		"the element's children":       {at: "dialog</p>", off: 2},
	}
	tree := apptest.App(t, map[string]string{
		"ui/package.json": `{"name":"ui","exports":{"./jsx-runtime":{"types":"./jsx-runtime.d.ts"},"./jsx-dev-runtime":{"types":"./jsx-runtime.d.ts"}}}`,
		"ui/jsx-runtime.d.ts": `export namespace JSX { interface IntrinsicElements { [tag: string]: Record<string, unknown> } type Element = unknown }
export declare function jsx(type: unknown, props: unknown): JSX.Element;
export declare function jsxs(type: unknown, props: unknown): JSX.Element;`,
	})
	app := apptest.App(t, map[string]string{"src/main.tsx": main})
	program, errs, err := newProgram(Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui"})
	require.NoError(t, err)
	require.Empty(t, errs)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.tsx")))
	require.NotNil(t, file)
	d := testFeatures(t, `{
    "html.elements.dialog": {"kind": "feature", "name": "html.elements.dialog", "status": {"by_compat_key": {"html.elements.dialog": {"baseline": "high", "support": {"chrome": "37"}}}}},
    "html.global_attributes.popover": {"kind": "feature", "name": "html.global_attributes.popover", "status": {"by_compat_key": {"html.global_attributes.popover": {"baseline": "high", "support": {"chrome": "114"}}}}},
    "html.global_attributes.hidden": {"kind": "feature", "name": "html.global_attributes.hidden", "status": {"by_compat_key": {"html.global_attributes.hidden": {"baseline": "high", "support": {"chrome": "10"}}}}},
    "html.global_attributes.hidden.until-found": {"kind": "feature", "name": "html.global_attributes.hidden.until-found", "status": {"by_compat_key": {"html.global_attributes.hidden.until-found": {"baseline": "high", "support": {"chrome": "102"}}}}}
  }`)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pos := strings.Index(main, tt.at) + tt.off

			got, ok := featureAt(t.Context(), program, file, pos, d)

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Key)
		})
	}
}
