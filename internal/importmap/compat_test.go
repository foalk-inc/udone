package importmap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/jsx"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/tailwind"
	"github.com/foalk-inc/udone/internal/viteenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bundlerApp is written as for a bundler, and imports no package but the one
// in pkgDir, behind an alias.
func bundlerApp(t *testing.T) (app, pkgDir string) {
	t.Helper()
	app, pkgDir = t.TempDir(), t.TempDir()
	write := func(dir, name, content string) {
		file := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	write(app, "index.html", `<script type="module" src="/src/main.ts"></script>`)
	write(app, "tsconfig.json", `{"compilerOptions": {"paths": {"@/*": ["./src/*"]}}}`)
	write(app, "src/main.ts", `import { a } from "@/lib/a"; import "./style.css"; console.log(a);`)
	write(app, "src/lib/a.ts", `export { greet as a } from "greet";`)
	write(app, "src/style.css", `@import "tailwindcss"; p { background: url("./missing.png") }`)
	write(pkgDir, "greet/package.json", `{"name": "greet", "version": "1.0.0", "exports": "./index.js"}`)
	write(pkgDir, "greet/index.js", `export const greet = 1;`)
	return app, pkgDir
}

func TestMake_Compat(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	c := jsx.Compiler{ImportSource: "react"}

	made, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, nil, []string{tailwind.Plugin})

	require.NoError(t, err)
	assert.Equal(t, map[string]string{"greet": "greet@1.0.0/index.js"}, made.Imports, "an alias is not a package, and what a style sheet imports is not either")
}

// All the plugins an app needs are named at once, with the field that turns
// them on.
func TestMake_NeedPlugins(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, nil, []string{CommonJSPlugin})

	require.Error(t, err)
	assert.Equal(t, `the app needs plugins it does not have on:
  tailwind       src/style.css uses Tailwind, to compile Tailwind CSS 4
Turn them on in package.json:
  "udone": { "plugins": ["commonjs", "tailwind"] }
What each one does: https://docs.udone.dev/plugins`, err.Error())
}

func TestMake_UnknownPlugin(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, nil, []string{"tailwindcss"})

	assert.ErrorContains(t, err, `unknown plugin "tailwindcss" in udone.plugins; the plugins are:`)
	assert.ErrorContains(t, err, "\n  tailwind       compile Tailwind CSS 4")
}

// The app imports a package's style sheet as bundlers let it: the import map
// sends it to a module that adds it to the page, and the record holds the
// files the sheet pulls in too, which build hosts beside it.
func TestMake_PackageStyleSheet(t *testing.T) {
	app, pkgDir := bundlerApp(t)
	write := func(name, content string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "greet", name), []byte(content), 0o644))
	}
	write("package.json", `{"name": "greet", "version": "1.0.0"}`)
	write("style.css", `@import "./base.css"; p { background: url(./bg.png) } @font-face { src: url("font.woff2?#iefix") } a { background: url(data:image/png;base64,AA) }`)
	write("base.css", `body { background: url(./missing.png) }`)
	write("bg.png", "png")
	write("font.woff2", "font")
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(`import "greet/style.css";`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	made, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, nil, []string{tailwind.Plugin})

	require.NoError(t, err)
	assert.Equal(t, []string{"greet/style.css"}, made.Styles)
	assert.Equal(t, "greet@1.0.0/style.css", made.Imports["greet/style.css"])
	for _, file := range []string{"style.css", "base.css", "bg.png", "font.woff2"} {
		assert.Contains(t, made.Production.Integrity, "greet@1.0.0/"+file)
	}
	assert.NotContains(t, made.Integrity, "greet@1.0.0/missing.png", "the browser does not find it either")
	assert.NotContains(t, made.Production.Preload, "greet@1.0.0/style.css", "a style sheet is not a module")
	head, err := made.Head("/npm/", func(path string) string { return "/@udone/" + path }, "development")
	require.NoError(t, err)
	assert.Contains(t, head, `"greet/style.css":"/@udone/css/greet/style.css.js"`)
	file, integrity, ok := made.Style("greet/style.css")
	assert.True(t, ok)
	assert.Equal(t, "greet@1.0.0/style.css", file)
	assert.Equal(t, made.Integrity[file], integrity)
}

// What only bundlers make of a package's style sheet is an error.
func TestMake_PackageStyleSheet_Unsupported(t *testing.T) {
	tests := map[string]struct {
		main, index, want string
	}{
		"imported by the package": {
			main: `import { greet } from "greet"; console.log(greet);`, index: `import "./style.css"; export const greet = 1;`,
			want: `greet/index.js imports "./style.css", a .css file of a package, which a browser cannot load as a module`,
		},
		"a CSS module": {
			main: `import "greet/style.module.css";`, index: `export const greet = 1;`,
			want: `src/main.ts imports "greet/style.module.css": CSS modules are not supported`,
		},
		"importing another package's sheet": {
			main: `import "greet/themed.css";`, index: `export const greet = 1;`,
			want: `greet/themed.css imports "base/theme.css", a style sheet of another package, which udone does not serve`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app, pkgDir := bundlerApp(t)
			for file, content := range map[string]string{
				"package.json": `{"name": "greet", "version": "1.0.0"}`, "index.js": tt.index,
				"style.css": `p {}`, "style.module.css": `.a {}`, "themed.css": `@import "base/theme.css";`,
			} {
				require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "greet", file), []byte(content), 0o644))
			}
			require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(tt.main), 0o644))
			c := jsx.Compiler{ImportSource: "react"}

			_, err := Make(t.Context(), c, c, app, pkgDir, []npm.Package{{Name: "greet", Version: "1.0.0"}}, nil, []string{tailwind.Plugin})

			assert.ErrorContains(t, err, tt.want)
		})
	}
}

// A style sheet the page links is not among what the modules import, and
// needs the plugin all the same.
func TestMake_NeedPlugins_LinkedSheet(t *testing.T) {
	app, pkgDir := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "index.html"), []byte(`<link rel="stylesheet" href="/src/style.css"><script type="module" src="/src/main.ts"></script>`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(`console.log(1);`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "style.css"), []byte(`@import "tailwindcss";`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, nil, nil)

	assert.ErrorContains(t, err, "tailwind       src/style.css uses Tailwind")
}

func TestMake_NeedPlugins_ViteEnv(t *testing.T) {
	app, pkgDir := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "index.html"), []byte(`<script type="module" src="/src/main.tsx"></script>`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.tsx"), []byte(`const api: string = import.meta.env.VITE_API; console.log(api);`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, nil, nil)
	assert.ErrorContains(t, err, "vite-env       src/main.tsx reads import.meta.env, to read import.meta.env as Vite defines it")

	_, err = Make(t.Context(), c, c, app, pkgDir, nil, nil, []string{viteenv.Plugin})
	assert.NoError(t, err)
}

// An asset needs no plugin, though esbuild has no loader for it.
func TestMake_Asset(t *testing.T) {
	app, pkgDir := t.TempDir(), t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(app, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(app, "index.html"), []byte(`<script type="module" src="/src/main.ts"></script>`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "main.ts"), []byte(`import logo from "./logo.svg"; console.log(logo);`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(app, "src", "logo.svg"), []byte(`<svg/>`), 0o644))
	c := jsx.Compiler{ImportSource: "react"}

	_, err := Make(t.Context(), c, c, app, pkgDir, nil, nil, nil)

	assert.NoError(t, err)
}
