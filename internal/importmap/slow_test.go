package importmap_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/foalk-inc/udone/internal/npm"
	"github.com/foalk-inc/udone/internal/npm/npmtest"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// barrelPackage is a package whose entry re-exports count files, as I0 and on,
// and ends with own, code of its own.
func barrelPackage(t *testing.T, name string, count int, sideEffectsFree bool, own string) npm.Package {
	t.Helper()
	manifest := fmt.Sprintf(`{"name":%q,"version":"1.0.0","type":"module","main":"index.js","sideEffects":%t}`, name, !sideEffectsFree)
	files := map[string]string{"package.json": manifest}
	var entry strings.Builder
	for i := range count {
		fmt.Fprintf(&entry, "export { default as I%d } from \"./i%d.js\";\n", i, i)
		files[fmt.Sprintf("i%d.js", i)] = "export default 1;"
	}
	files["index.js"] = entry.String() + own
	p, _ := npmtest.Package(t, name, "1.0.0", files)
	return p
}

func TestMake_Slow(t *testing.T) {
	widget := func(t *testing.T) npm.Package {
		p, _ := npmtest.Package(t, "widget", "1.0.0", map[string]string{
			"package.json": `{"name":"widget","version":"1.0.0","type":"module","main":"index.js"}`,
			"index.js":     `import { I1 } from "icons"; export const widget = I1;`,
		})
		return p
	}
	whole := `import * as icons from "icons"; console.log(icons);`
	tests := map[string]struct {
		files      int
		marked     bool
		withWidget bool
		own        string
		main       string
		want       []importmap.Slow
	}{
		"used whole": {
			files: 120, marked: true, main: whole,
			want: []importmap.Slow{{Specifier: "icons", Files: 121, App: "src/main.tsx"}},
		},
		"used whole, with code of its own": {
			files: 120, marked: true, own: "export const make = () => [1].map(String);", main: whole,
			want: []importmap.Slow{{Specifier: "icons", Files: 121, App: "src/main.tsx"}},
		},
		"a package imports it too": {
			files: 120, marked: true, withWidget: true,
			main: `import { I0 } from "icons"; import { widget } from "widget"; console.log(I0, widget);`,
			want: []importmap.Slow{{Specifier: "icons", Files: 121, Package: "widget"}},
		},
		"only the names it uses": {files: 120, marked: true, main: `import { I0 } from "icons"; console.log(I0);`},
		"too small to matter":    {files: 5, marked: true, main: whole},
		"loads whole either way": {files: 120, marked: false, main: whole},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
			defer cancel()
			packages := []npm.Package{barrelPackage(t, "icons", tt.files, tt.marked, tt.own)}
			if tt.withWidget {
				packages = append(packages, widget(t))
			}
			cache := t.TempDir()
			tree := filepath.Join(cache, "tree")
			require.NoError(t, npmtest.Client(t, "").Fetch(ctx, cache, tree, packages))
			app := apptest.App(t, map[string]string{"index.html": mainPage, "src/main.tsx": tt.main})

			made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, packages, nil, nil)

			require.NoError(t, err)
			assert.Equal(t, tt.want, made.Slow)
			assert.Equal(t, tt.want, made.Production.Slow)
		})
	}
}

func TestSlow_String(t *testing.T) {
	tests := map[string]struct {
		slow importmap.Slow
		want []string
	}{
		"the app's doing": {
			slow: importmap.Slow{Specifier: "icons", Files: 121, App: "src/Menu.tsx"},
			want: []string{"src/Menu.tsx uses icons as a whole", "121", `import { name } from "icons"`},
		},
		"a package's": {
			slow: importmap.Slow{Specifier: "icons", Files: 121, Package: "widget"},
			want: []string{"121", "widget imports it too"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := tt.slow.String()

			for _, want := range tt.want {
				assert.Contains(t, got, want)
			}
		})
	}
}

func TestMap_Mended(t *testing.T) {
	made := importmap.Map{Slow: []importmap.Slow{
		{Specifier: "icons", App: "src/main.tsx"},
		{Specifier: "shared", Package: "widget"},
	}}
	imports := map[string]bool{"icons": true, "shared": true}
	tests := map[string]struct {
		app  importmap.App
		want []string
	}{
		"still used whole": {app: importmap.App{Imports: imports, Whole: map[string]string{"icons": "src/main.tsx"}}},
		"now by name":      {app: importmap.App{Imports: imports}, want: []string{"icons"}},
		"no longer used":   {app: importmap.App{}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, made.Mended(&tt.app))
		})
	}
}
