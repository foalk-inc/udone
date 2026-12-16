package importmap_test

import (
	"context"
	"fmt"
	"maps"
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
	files := barrelFiles(count, own)
	files["package.json"] = manifest
	p, _ := npmtest.Package(t, name, "1.0.0", files)
	return p
}

// barrelFiles are the code files of barrelPackage.
func barrelFiles(count int, own string) map[string]string {
	files := map[string]string{}
	var entry strings.Builder
	for i := range count {
		fmt.Fprintf(&entry, "export { default as I%d } from \"./i%d.js\";\n", i, i)
		files[fmt.Sprintf("i%d.js", i)] = "export default 1;"
	}
	files["index.js"] = entry.String() + own
	return files
}

// barrelBytes is what the code files of barrelPackage weigh together.
func barrelBytes(count int, own string) int {
	total := 0
	for _, content := range barrelFiles(count, own) {
		total += len(content)
	}
	return total
}

func TestMake_Slow(t *testing.T) {
	widget := func(tb testing.TB) npm.Package {
		tb.Helper()
		p, _ := npmtest.Package(tb, "widget", "1.0.0", map[string]string{
			"package.json": `{"name":"widget","version":"1.0.0","type":"module","main":"index.js"}`,
			"index.js":     `import { I1 } from "icons"; export const widget = I1;`,
		})
		return p
	}
	whole := `import * as icons from "icons"; console.log(icons);`
	own := "export const make = () => [1].map(String);"
	tests := map[string]struct {
		files      int
		marked     bool
		withWidget bool
		own        string
		main       string
		more       map[string]string // other files of the app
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
		"imports a name its entry defines or changes itself": {
			files: 120, marked: true, own: own,
			main: `import { I0 } from "icons"; import { draw } from "./draw"; console.log(I0, draw);`,
			more: map[string]string{"src/draw.ts": `import { make, I1 } from "icons"; export const draw = () => make(I1);`},
			want: []importmap.Slow{{Specifier: "icons", Files: 121, App: "src/draw.ts", Names: []string{"make"}, Bytes: barrelBytes(120, own)}},
		},
		"imports names its entry defines or changes itself": {
			files: 120, marked: true, own: own + "export const other = 1;",
			main: `import { I0, other, make } from "icons"; console.log(I0, other, make);`,
			want: []importmap.Slow{{Specifier: "icons", Files: 121, App: "src/main.tsx", Names: []string{"make", "other"}, Bytes: barrelBytes(120, own+"export const other = 1;")}},
		},
		"imports only names its entry re-exports, with code of its own": {
			files: 120, marked: true, own: own, main: `import { I0 } from "icons"; console.log(I0);`,
		},
		"imports a name its entry defines or changes itself, too small to matter": {
			files: 5, marked: true, own: own, main: `import { make } from "icons"; console.log(make);`,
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
			files := map[string]string{"index.html": mainPage, "src/main.tsx": tt.main}
			maps.Copy(files, tt.more)
			app := apptest.App(t, files)

			made, err := importmap.Make(ctx, wasmtest.Helper(t), wasmtest.Helper(t).Production(), app, tree, packages, nil)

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
		"a name the entry defines or changes itself": {
			slow: importmap.Slow{Specifier: "lucide", Files: 2195, App: "src/icons.tsx", Names: []string{"createIcons", "icons"}, Bytes: 1_234_567},
			want: []string{`src/icons.tsx imports createIcons, icons from "lucide", which its entry defines or changes itself`, "all 2195 of its files", "1235 kB", "import only names the entry re-exports"},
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
		{Specifier: "lucide", App: "src/icons.tsx", Names: []string{"createIcons", "icons"}},
		{Specifier: "shared", Package: "widget"},
	}}
	imports := map[string]bool{"icons": true, "lucide": true, "shared": true}
	stillOwn := map[string][]string{"lucide": {"House", "createIcons"}}
	tests := map[string]struct {
		app  importmap.App
		want []string
	}{
		"still used whole": {app: importmap.App{Imports: imports, Names: stillOwn, Whole: map[string]string{"icons": "src/main.tsx"}}},
		"now by name":      {app: importmap.App{Imports: imports, Names: stillOwn}, want: []string{"icons"}},
		"own name dropped": {
			app:  importmap.App{Imports: imports, Names: map[string][]string{"lucide": {"House"}}, Whole: map[string]string{"icons": "src/main.tsx"}},
			want: []string{"lucide"},
		},
		"one of the own names left": {
			app: importmap.App{Imports: imports, Names: map[string][]string{"lucide": {"House", "icons"}}, Whole: map[string]string{"icons": "src/main.tsx"}},
		},
		"no longer used": {app: importmap.App{}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, made.Mended(&tt.app))
		})
	}
}
