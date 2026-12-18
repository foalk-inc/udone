package check_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// data is web-features' data.json with the keys the tests look for, each a
// feature of its own, named after its key.
const data = `{
  "browsers": {
    "chrome": {"name": "Chrome"}, "chrome_android": {"name": "Chrome Android"}, "edge": {"name": "Edge"},
    "firefox": {"name": "Firefox"}, "firefox_android": {"name": "Firefox for Android"},
    "safari": {"name": "Safari"}, "safari_ios": {"name": "Safari on iOS"}
  },
  "features": {
    "html.elements.dialog": {"kind": "feature", "name": "html.elements.dialog", "status": {"by_compat_key": {"html.elements.dialog": {"baseline": "high", "support": {"chrome": "37"}}}}},
    "html.elements.input.type_date": {"kind": "feature", "name": "html.elements.input.type_date", "status": {"by_compat_key": {"html.elements.input.type_date": {"baseline": "high", "support": {"chrome": "20"}}}}},
    "html.global_attributes.popover": {"kind": "feature", "name": "html.global_attributes.popover", "status": {"by_compat_key": {"html.global_attributes.popover": {"baseline": "high", "support": {"chrome": "114"}}}}},
    "html.global_attributes.hidden": {"kind": "feature", "name": "html.global_attributes.hidden", "status": {"by_compat_key": {"html.global_attributes.hidden": {"baseline": "high", "support": {"chrome": "10"}}}}},
    "html.global_attributes.hidden.until-found": {"kind": "feature", "name": "html.global_attributes.hidden.until-found", "status": {"by_compat_key": {"html.global_attributes.hidden.until-found": {"baseline": "high", "support": {"chrome": "102"}}}}},
    "html.global_attributes.tabindex": {"kind": "feature", "name": "html.global_attributes.tabindex", "status": {"by_compat_key": {"html.global_attributes.tabindex": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "javascript.statements.import.import_attributes.type_json": {"kind": "feature", "name": "JSON modules", "status": {"by_compat_key": {"javascript.statements.import.import_attributes.type_json": {"baseline": "low", "support": {"chrome": "123"}}}}},
    "api.fetch": {"kind": "feature", "name": "api.fetch", "status": {"by_compat_key": {"api.fetch": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.structuredClone": {"kind": "feature", "name": "api.structuredClone", "status": {"by_compat_key": {"api.structuredClone": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.console.log": {"kind": "feature", "name": "api.console.log", "status": {"by_compat_key": {"api.console.log": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.Document.startViewTransition": {"kind": "feature", "name": "api.Document.startViewTransition", "status": {"by_compat_key": {"api.Document.startViewTransition": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.Element.append": {"kind": "feature", "name": "api.Element.append", "status": {"by_compat_key": {"api.Element.append": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.Element.animate": {"kind": "feature", "name": "api.Element.animate", "status": {"by_compat_key": {"api.Element.animate": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.ResizeObserver": {"kind": "feature", "name": "api.ResizeObserver", "status": {"by_compat_key": {"api.ResizeObserver": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.ResizeObserver.ResizeObserver": {"kind": "feature", "name": "api.ResizeObserver.ResizeObserver", "status": {"by_compat_key": {"api.ResizeObserver.ResizeObserver": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.ResizeObserver.observe": {"kind": "feature", "name": "api.ResizeObserver.observe", "status": {"by_compat_key": {"api.ResizeObserver.observe": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "javascript.builtins.Array.at": {"kind": "feature", "name": "javascript.builtins.Array.at", "status": {"by_compat_key": {"javascript.builtins.Array.at": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "javascript.builtins.Set.union": {"kind": "feature", "name": "javascript.builtins.Set.union", "status": {"by_compat_key": {"javascript.builtins.Set.union": {"baseline": "low", "support": {"chrome": "122"}}}}},
    "javascript.builtins.TypedArray.at": {"kind": "feature", "name": "javascript.builtins.TypedArray.at", "status": {"by_compat_key": {"javascript.builtins.TypedArray.at": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "javascript.builtins.Object.groupBy": {"kind": "feature", "name": "javascript.builtins.Object.groupBy", "status": {"by_compat_key": {"javascript.builtins.Object.groupBy": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.display": {"kind": "feature", "name": "css.properties.display", "status": {"by_compat_key": {"css.properties.display": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.display.grid": {"kind": "feature", "name": "css.properties.display.grid", "status": {"by_compat_key": {"css.properties.display.grid": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.selectors.has": {"kind": "feature", "name": "css.selectors.has", "status": {"by_compat_key": {"css.selectors.has": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.apply": {"kind": "feature", "name": "css.at-rules.apply", "status": {"by_compat_key": {"css.at-rules.apply": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.script.type.importmap": {"kind": "feature", "name": "html.elements.script.type.importmap", "status": {"by_compat_key": {"html.elements.script.type.importmap": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.layer": {"kind": "feature", "name": "css.at-rules.layer", "status": {"by_compat_key": {"css.at-rules.layer": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.property": {"kind": "feature", "name": "css.at-rules.property", "status": {"by_compat_key": {"css.at-rules.property": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.color.color-mix": {"kind": "feature", "name": "css.types.color.color-mix", "status": {"by_compat_key": {"css.types.color.color-mix": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.color.oklch": {"kind": "feature", "name": "css.types.color.oklch", "status": {"by_compat_key": {"css.types.color.oklch": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.container-type": {"kind": "feature", "name": "css.properties.container-type", "status": {"by_compat_key": {"css.properties.container-type": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.container-type.inline-size": {"kind": "feature", "name": "css.properties.container-type.inline-size", "status": {"by_compat_key": {"css.properties.container-type.inline-size": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.color.light-dark": {"kind": "feature", "name": "css.types.color.light-dark", "status": {"by_compat_key": {"css.types.color.light-dark": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.color": {"kind": "feature", "name": "css.properties.color", "status": {"by_compat_key": {"css.properties.color": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "api.Window.requestIdleCallback": {"kind": "feature", "name": "api.Window.requestIdleCallback", "status": {"by_compat_key": {"api.Window.requestIdleCallback": {"baseline": "high", "support": {"chrome": "1"}}}}}
  }
}`

func features(t *testing.T) *baseline.Data {
	t.Helper()
	d, err := baseline.Parse([]byte(data))
	require.NoError(t, err)
	return d
}

func TestCheck_Features(t *testing.T) {
	tests := map[string]struct {
		main string
		want []string // "line:col key"
	}{
		"a global function": {
			main: `const c = structuredClone({});`,
			want: []string{"1:11 api.structuredClone"},
		},
		"a method of a global, put on the global": {
			main: `console.log(1);`,
			want: []string{"1:9 api.console.log"},
		},
		"a method of the DOM": {
			main: `document.startViewTransition();`,
			want: []string{"1:10 api.Document.startViewTransition"},
		},
		"a method of a mixin, put on the interface that includes it": {
			main: `declare const div: HTMLDivElement; div.append("x");`,
			want: []string{"1:40 api.Element.append"},
		},
		"a constructor and its method": {
			main: `new ResizeObserver(() => {}).observe(document.body);`,
			want: []string{"1:5 api.ResizeObserver.ResizeObserver", "1:30 api.ResizeObserver.observe"},
		},
		"a method of a JavaScript built-in": {
			main: `const n = [1, 2].at(-1);`,
			want: []string{"1:18 javascript.builtins.Array.at"},
		},
		"a method of a readonly array, put on Array": {
			main: `const xs = [1, 2] as const; const n = xs.at(-1);`,
			want: []string{"1:42 javascript.builtins.Array.at"},
		},
		"a method of a readonly set, put on Set": {
			main: `declare const s: ReadonlySet<number>; const u = s.union(new Set([1]));`,
			want: []string{"1:51 javascript.builtins.Set.union"},
		},
		"a method of a typed array, put on TypedArray": {
			main: `const n = new Uint8Array(2).at(0);`,
			want: []string{"1:29 javascript.builtins.TypedArray.at"},
		},
		"a static method": {
			main: `const g = Object.groupBy([1], (n) => String(n));`,
			want: []string{"1:18 javascript.builtins.Object.groupBy"},
		},
		"a method of the DOM, on a class of the app's that extends it": {
			main: `class Item extends HTMLElement { connectedCallback() { this.animate([], 1); } }`,
			want: []string{"1:61 api.Element.animate"},
		},
		"a global, through window": {
			main: `window.fetch("/"); globalThis.structuredClone(1);`,
			want: []string{"1:8 api.fetch", "1:31 api.structuredClone"},
		},
		"a type is no use": {
			main: `let o: ResizeObserver | undefined; let f: typeof fetch | undefined; console.info(o, f);`,
		},
		"what the app declares is not the platform's": {
			main: `function structuredClone(x: number) { return x; } const n = structuredClone(1);`,
		},
		"what a package declares is not the platform's": {
			main: `import { fetch } from "kit"; fetch();`,
		},
	}
	tree := apptest.App(t, map[string]string{
		"kit/package.json": `{"name":"kit","types":"./index.d.ts"}`,
		"kit/index.d.ts":   `export declare function fetch(): void;`,
	})
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main + "\nexport {};"})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, Features: features(t)})

			require.NoError(t, err)
			assert.Empty(t, got.Errors)
			var uses []string
			for _, u := range got.Uses {
				assert.Equal(t, "src/main.ts", u.File)
				uses = append(uses, fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestCheck_GuardedFeatures(t *testing.T) {
	tests := map[string]struct {
		main string
		want []string // "line:col key", with " guarded" when the use is
	}{
		"an if's test, and what runs when it passes": {
			main: `if (document.startViewTransition) { document.startViewTransition(); }`,
			want: []string{"1:14 api.Document.startViewTransition guarded", "1:46 api.Document.startViewTransition guarded"},
		},
		"what the test does not test": {
			main: `if (document.startViewTransition) { [1].at(0); }`,
			want: []string{"1:14 api.Document.startViewTransition guarded", "1:41 javascript.builtins.Array.at"},
		},
		"what runs when the test fails": {
			main: `if (document.startViewTransition) { } else { document.startViewTransition(); }`,
			want: []string{"1:14 api.Document.startViewTransition guarded", "1:55 api.Document.startViewTransition"},
		},
		"typeof and &&, which covers the constructor": {
			main: `typeof ResizeObserver !== "undefined" && new ResizeObserver(() => {});`,
			want: []string{"1:8 api.ResizeObserver guarded", "1:46 api.ResizeObserver.ResizeObserver guarded"},
		},
		"a member tested with in": {
			main: `if ("startViewTransition" in document) { document.startViewTransition(); }`,
			want: []string{"1:51 api.Document.startViewTransition guarded"},
		},
		"a call through ?.": {
			main: `document.startViewTransition?.();`,
			want: []string{"1:10 api.Document.startViewTransition guarded"},
		},
		"a conditional expression": {
			main: `export const c = structuredClone ? structuredClone(1) : 1;`,
			want: []string{"1:18 api.structuredClone guarded", "1:36 api.structuredClone guarded"},
		},
		"a use the app does not test": {
			main: `document.startViewTransition();`,
			want: []string{"1:10 api.Document.startViewTransition"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main + "\nexport {};"})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir(), Features: features(t)})

			require.NoError(t, err)
			var uses []string
			for _, u := range got.Uses {
				use := fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key)
				if u.Guarded {
					use += " guarded"
				}
				uses = append(uses, use)
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestCheck_FeaturesOfAnAppInNodeModules(t *testing.T) {
	app := filepath.Join(t.TempDir(), "node_modules", "app")
	apptest.Write(t, filepath.Join(app, "src", "main.ts"), "fetch(\"/\");\nexport {};")

	got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir(), Features: features(t)})

	require.NoError(t, err)
	require.Len(t, got.Uses, 1, "only the path within the app says a file is a package's")
	assert.Equal(t, "src/main.ts", got.Uses[0].File)
}

func TestCheck_NoFeatures(t *testing.T) {
	app := apptest.App(t, map[string]string{"src/main.ts": `console.log(structuredClone(1));`})

	got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir()})

	require.NoError(t, err)
	assert.Nil(t, got.Uses, "without data, nothing is looked up")
}

func TestCheck_Styles(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		want  []string // "file:line:col key"
	}{
		"style sheets beside the code, sorted with it": {
			files: map[string]string{
				"src/main.ts":    "fetch(\"/\");\nexport {};",
				"src/app.css":    ".a { display: grid }",
				"src/b/b.css":    ".b:has(img) {}",
				"src/.cache.css": ".c { display: grid }",
				"public/x.css":   ".d { display: grid }",
			},
			want: []string{"src/app.css:1:6 css.properties.display", "src/app.css:1:15 css.properties.display.grid", "src/b/b.css:1:3 css.selectors.has", "src/main.ts:1:1 api.fetch"},
		},
		"an app of style sheets alone": {
			files: map[string]string{"src/app.css": ".a { display: grid }"},
			want:  []string{"src/app.css:1:6 css.properties.display", "src/app.css:1:15 css.properties.display.grid"},
		},
		"Tailwind's @apply, in a sheet Tailwind compiles through an @import": {
			files: map[string]string{
				"src/index.css": "@import \"./theme.css\";\n.a { @apply flex; }",
				"src/theme.css": "@import \"tailwindcss\";",
			},
			want: nil,
		},
		"CSS's @apply, in a sheet Tailwind does not compile": {
			files: map[string]string{"src/app.css": ".a { @apply --b; }"},
			want:  []string{"src/app.css:1:6 css.at-rules.apply"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, tt.files)

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir(), Features: features(t)})

			require.NoError(t, err)
			assert.Empty(t, got.Errors)
			var uses []string
			for _, u := range got.Uses {
				uses = append(uses, fmt.Sprintf("%s:%d:%d %s", u.File, u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestCheck_StylesOfThePage(t *testing.T) {
	app := apptest.App(t, map[string]string{
		"index.html":  "<!doctype html>\n<style>.a:has(img) { display: grid }</style>\n<div style=\"container-type: inline-size\"></div>",
		"src/app.css": ".b { display: grid }",
	})

	got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir(), Features: features(t)})

	require.NoError(t, err)
	var uses []string
	for _, u := range got.Uses {
		uses = append(uses, u.Pos()+" "+u.Key)
	}
	assert.Equal(t, []string{
		"index.html:2:10 css.selectors.has", "index.html:2:22 css.properties.display", "index.html:2:31 css.properties.display.grid",
		"index.html:3:13 css.properties.container-type", "index.html:3:29 css.properties.container-type.inline-size",
		"src/app.css:1:6 css.properties.display", "src/app.css:1:15 css.properties.display.grid",
	}, uses)
}

func TestCheck_StylesInJSX(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"ui/package.json": `{"name":"ui","exports":{"./jsx-runtime":{"types":"./jsx-runtime.d.ts"},"./jsx-dev-runtime":{"types":"./jsx-runtime.d.ts"}}}`,
		"ui/jsx-runtime.d.ts": `export namespace JSX { interface IntrinsicElements { div: { style?: string | Record<string, string | number>; title?: string } } type Element = unknown }
export declare function jsx(type: unknown, props: unknown): JSX.Element;
export declare function jsxs(type: unknown, props: unknown): JSX.Element;`,
	})
	tests := map[string]struct {
		main string
		want []string
	}{
		"a style object, as React names its properties": {
			main: `export const a = <div style={{ containerType: "inline-size", display: "grid", opacity: 1 }} />;`,
			want: []string{"src/main.tsx:1:32 css.properties.container-type", "src/main.tsx:1:48 css.properties.container-type.inline-size", "src/main.tsx:1:62 css.properties.display", "src/main.tsx:1:72 css.properties.display.grid"},
		},
		"a style object, as Solid names its properties": {
			main: "export const a = <div style={{ \"container-type\": `inline-size`, color: \"light-dark(#000, #fff)\" }} />;",
			want: []string{"src/main.tsx:1:32 css.properties.container-type", "src/main.tsx:1:51 css.properties.container-type.inline-size", "src/main.tsx:1:65 css.properties.color", "src/main.tsx:1:73 css.types.color.light-dark"},
		},
		"a style string, as declarations": {
			main: `export const a = <div style="display: grid" />;`,
			want: []string{"src/main.tsx:1:30 css.properties.display", "src/main.tsx:1:39 css.properties.display.grid"},
		},
		"custom properties, computed names and other attributes are no use": {
			main: `const k = "display"; export const a = <div style={{ "--x": "grid", [k]: "grid" }} title="display: grid" />;`,
			want: nil,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.tsx": tt.main})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui", Features: features(t)})

			require.NoError(t, err)
			assert.Empty(t, got.Errors)
			var uses []string
			for _, u := range got.Uses {
				uses = append(uses, u.Pos()+" "+u.Key)
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

// htmlJSX is a JSX runtime whose elements take any attribute.
var htmlJSX = map[string]string{
	"ui/package.json": `{"name":"ui","exports":{"./jsx-runtime":{"types":"./jsx-runtime.d.ts"},"./jsx-dev-runtime":{"types":"./jsx-runtime.d.ts"}}}`,
	"ui/jsx-runtime.d.ts": `export namespace JSX { interface IntrinsicElements { [tag: string]: Record<string, unknown> } type Element = unknown }
export declare function jsx(type: unknown, props: unknown): JSX.Element;
export declare function jsxs(type: unknown, props: unknown): JSX.Element;`,
}

func TestCheck_HTMLInJSX(t *testing.T) {
	tests := map[string]struct {
		main string
		want []string
	}{
		"an element, at its name": {
			main: `export const a = <dialog open />;`,
			want: []string{"src/main.tsx:1:19 html.elements.dialog"},
		},
		"a global attribute and its value": {
			main: `export const a = <div popover hidden="until-found" />;`,
			want: []string{"src/main.tsx:1:23 html.global_attributes.popover", "src/main.tsx:1:31 html.global_attributes.hidden", "src/main.tsx:1:39 html.global_attributes.hidden.until-found"},
		},
		"an input's type, a string in braces": {
			main: `export const a = <input type={"date"} />;`,
			want: []string{"src/main.tsx:1:32 html.elements.input.type_date"},
		},
		"an attribute as React names it": {
			main: `export const a = <div tabIndex={0} />;`,
			want: []string{"src/main.tsx:1:23 html.global_attributes.tabindex"},
		},
		"a value not a string, only the attribute": {
			main: `declare const h: string; export const a = <div hidden={h} />;`,
			want: []string{"src/main.tsx:1:48 html.global_attributes.hidden"},
		},
		"a component, nothing": {
			main: `const Dialog = (p: { popover?: boolean }) => p; export const a = <Dialog popover />;`,
		},
	}
	tree := apptest.App(t, htmlJSX)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.tsx": tt.main})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui", Features: features(t)})

			require.NoError(t, err)
			assert.Empty(t, got.Errors)
			var uses []string
			for _, u := range got.Uses {
				uses = append(uses, u.Pos()+" "+u.Key)
			}
			assert.Equal(t, tt.want, uses)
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
	tree := apptest.App(t, htmlJSX)
	app := apptest.App(t, map[string]string{"src/main.tsx": main})
	program, errs, err := check.NewProgram(check.Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui"})
	require.NoError(t, err)
	require.Empty(t, errs)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.tsx")))
	require.NotNil(t, file)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pos := strings.Index(main, tt.at) + tt.off

			got, ok := check.FeatureAt(t.Context(), program, file, pos, features(t))

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Key)
		})
	}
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
	program, errs, err := check.NewProgram(check.Config{AppDir: app, PkgDir: tree, JSXImportSource: "ui"})
	require.NoError(t, err)
	require.Empty(t, errs)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.tsx")))
	require.NotNil(t, file)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pos := strings.Index(main, tt.at) + tt.off

			got, ok := check.FeatureAt(t.Context(), program, file, pos, features(t))

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Key)
		})
	}
}

func TestCheck_Needs(t *testing.T) {
	tests := map[string]struct {
		plugins []string
		record  string   // js.importmap.json, if any
		want    []string // "by key"
	}{
		"import maps, which every page loads its modules through": {
			want: []string{"udone's import map html.elements.script.type.importmap"},
		},
		"what Tailwind's output uses, with the tailwind plugin": {
			plugins: []string{"tailwind"},
			want: []string{
				"udone's import map html.elements.script.type.importmap",
				"the tailwind plugin css.at-rules.layer", "the tailwind plugin css.at-rules.property",
				"the tailwind plugin css.types.color.color-mix", "the tailwind plugin css.types.color.oklch",
			},
		},
		"JSON modules, when a CommonJS package requires a .json file": {
			record: `{"lock": "", "imports": {}, "integrity": {}, "requires": {"a@1.0.0/index.js": {"./data.json": "a@1.0.0/data.json"}}, "production": {"imports": {}, "integrity": {}}}`,
			want: []string{
				"udone's import map html.elements.script.type.importmap",
				"the commonjs plugin javascript.statements.import.import_attributes.type_json",
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			files := map[string]string{"src/main.ts": "export {};"}
			if tt.record != "" {
				files["js.importmap.json"] = tt.record
			}
			app := apptest.App(t, files)

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir(), Plugins: tt.plugins, Features: features(t)})

			require.NoError(t, err)
			assert.Empty(t, got.Uses, "what udone, Tailwind and packages need is not the source's")
			var needs []string
			for _, u := range got.Needs {
				needs = append(needs, u.Pos()+" "+u.Key)
			}
			assert.Equal(t, tt.want, needs)
		})
	}
}

func TestCheck_ImportAttributes(t *testing.T) {
	tests := map[string]struct {
		main string
		want []string // "line:col key"
	}{
		"a JSON module, at its type": {
			main: `import data from "./data.json" with { type: "json" };` + "\nconsole.info(data);\n",
			want: []string{"1:45 javascript.statements.import.import_attributes.type_json"},
		},
		"a JSON module re-exported": {
			main: `export { default as data } from "./data.json" with { type: "json" };` + "\n",
			want: []string{"1:60 javascript.statements.import.import_attributes.type_json"},
		},
		"a type web-features has not, nothing": {
			main: `import data from "./data.json" with { type: "jsonc" };` + "\nconsole.info(data);\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main, "src/data.json": `{"a": 1}`})

			got, err := check.Check(t.Context(), check.Config{AppDir: app, PkgDir: t.TempDir(), Features: features(t)})

			require.NoError(t, err)
			assert.Empty(t, got.Errors)
			var uses []string
			for _, u := range got.Uses {
				uses = append(uses, fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestFeatureAt_ImportAttribute(t *testing.T) {
	const main = `import data from "./data.json" with { type: "json" };` + "\nconsole.info(data);\n"
	tests := map[string]struct {
		at   string // the text at whose start, plus offset, the editor hovers
		off  int
		want string // the key, or empty for none
	}{
		"the type's value":     {at: `"json" }`, off: 2, want: "javascript.statements.import.import_attributes.type_json"},
		"the attribute's name": {at: "type:", off: 1, want: "javascript.statements.import.import_attributes.type_json"},
		"the module's name":    {at: "./data", off: 3},
	}
	app := apptest.App(t, map[string]string{"src/main.ts": main, "src/data.json": `{"a": 1}`})
	program, errs, err := check.NewProgram(check.Config{AppDir: app, PkgDir: t.TempDir()})
	require.NoError(t, err)
	require.Empty(t, errs)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.ts")))
	require.NotNil(t, file)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pos := strings.Index(main, tt.at) + tt.off

			got, ok := check.FeatureAt(t.Context(), program, file, pos, features(t))

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Key)
		})
	}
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
	program, errs, err := check.NewProgram(check.Config{AppDir: app, PkgDir: t.TempDir()})
	require.NoError(t, err)
	require.Empty(t, errs)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.ts")))
	require.NotNil(t, file)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			pos := strings.Index(main, tt.at) + tt.off

			got, ok := check.FeatureAt(t.Context(), program, file, pos, features(t))

			assert.Equal(t, tt.want != "", ok)
			assert.Equal(t, tt.want, got.Key)
		})
	}
}
