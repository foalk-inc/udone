package viteglob

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testApp is an app with blog posts beside src, logos under src, and modules.
var testApp = fstest.MapFS{
	"content/posts/en/a.md":        {Data: []byte("# A\nbody \"quoted\"\n")},
	"content/posts/ja/b.md":        {Data: []byte("# B\n")},
	"content/posts/ja/.draft.md":   {Data: []byte("hidden")},
	"src/assets/partners/x.svg":    {Data: []byte("<svg/>")},
	"src/assets/partners/y.png":    {Data: []byte("png")},
	"src/assets/partners/z.txt":    {Data: []byte("not a logo")},
	"src/pages/one.tsx":            {Data: []byte("export default 1")},
	"src/pages/two.tsx":            {Data: []byte("export default 2")},
	"src/pages/data.json":          {Data: []byte(`{"n":1}`)},
	"src/pages/nested/three.tsx":   {Data: []byte("export default 3")},
	"src/node_modules/no/skip.tsx": {Data: []byte("")},
}

func TestGlob_Module(t *testing.T) {
	tests := map[string]struct {
		file, code string
		want       []string // in the rewritten code
		wantNot    []string
	}{
		"raw text, from the app's root": {
			file:    "src/lib/posts.ts",
			code:    `const posts = import.meta.glob("/content/posts/*/*.md", { query: "?raw", import: "default", eager: true });`,
			want:    []string{`const posts = ({"/content/posts/en/a.md": "# A\nbody \"quoted\"\n", "/content/posts/ja/b.md": "# B\n"});`},
			wantNot: []string{"hidden"},
		},
		"urls, with braces": {
			file: "src/components/Logos.tsx",
			code: `const logos = import.meta.glob("/src/assets/partners/*.{svg,png}", { query: "?url", import: "default", eager: true });`,
			want: []string{
				`"/src/assets/partners/x.svg": new URL("../assets/partners/x.svg", import.meta.url).href`,
				`"/src/assets/partners/y.png": new URL("../assets/partners/y.png", import.meta.url).href`,
			},
			wantNot: []string{"z.txt"},
		},
		"modules, relative, keyed as written": {
			file: "src/pages/index.ts",
			code: `export const pages = import.meta.glob("./*.tsx", { eager: true });`,
			want: []string{
				`import * as __udoneGlob0 from "./one.tsx";`,
				`import * as __udoneGlob1 from "./two.tsx";`,
				`export const pages = ({"./one.tsx": __udoneGlob0, "./two.tsx": __udoneGlob1});`,
			},
		},
		"one export of each module, ** spanning folders": {
			file:    "src/main.ts",
			code:    `const d = import.meta.glob("@/pages/**/*.tsx", { import: "default", eager: true });`,
			want:    []string{`"/src/pages/nested/three.tsx": __udoneGlob0["default"]`, `from "./pages/nested/three.tsx";`},
			wantNot: []string{"node_modules"},
		},
		"JSON with its import attribute": {
			file: "src/pages/index.ts",
			code: `const j = import.meta.glob("./*.json", { eager: true });`,
			want: []string{`import * as __udoneGlob0 from "./data.json" with { type: "json" };`},
		},
		"a pattern left out with !": {
			file:    "src/pages/index.ts",
			code:    `const p = import.meta.glob(["./*.tsx", "!./two.tsx"], { eager: true });`,
			want:    []string{`"./one.tsx"`},
			wantNot: []string{"two.tsx"},
		},
		"raw without import: a module of its text": {
			file: "src/main.ts",
			code: `const r = import.meta.glob("/content/posts/ja/*.md", { query: "?raw", eager: true });`,
			want: []string{`"/content/posts/ja/b.md": { default: "# B\n" }`},
		},
		"as a minifier writes it": {
			file: "src/main.ts",
			code: `const r=import.meta.glob("/content/posts/ja/*.md",{query:"?raw",import:"default",eager:!0});`,
			want: []string{`const r=({"/content/posts/ja/b.md": "# B\n"});`},
		},
		"after a regular expression that holds a quote": {
			file: "src/main.ts",
			code: `const esc = (s) => s.replace(/["']/g, ""); const r = import.meta.glob("/content/posts/ja/*.md", { query: "?raw", import: "default", eager: true });`,
			want: []string{`/["']/g`, `const r = ({"/content/posts/ja/b.md": "# B\n"});`},
		},
		"after a template literal with a substitution": {
			file: "src/main.ts",
			code: "const t = `a ${`b ${1}`} \"`; const r = import.meta.glob(\"/content/posts/ja/*.md\", { query: \"?raw\", import: \"default\", eager: true });",
			want: []string{`const r = ({"/content/posts/ja/b.md": "# B\n"});`},
		},
		"in a regular expression, left as it is": {
			file: "src/main.ts",
			code: `const re = /import.meta.glob\(/;`,
			want: []string{`const re = /import.meta.glob\(/;`},
		},
		"in a string, left as it is": {
			file: "src/main.ts",
			code: `f("import.meta.glob('./x')");`,
			want: []string{`f("import.meta.glob('./x')");`},
		},
		"nothing matches": {
			file: "src/main.ts",
			code: `const n = import.meta.glob("/nowhere/*.md", { eager: true });`,
			want: []string{`const n = ({});`},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, _, err := New([]string{Plugin}).Module(testApp, tt.file, tt.code)

			require.NoError(t, err)
			for _, w := range tt.want {
				assert.Contains(t, got, w)
			}
			for _, w := range tt.wantNot {
				assert.NotContains(t, got, w)
			}
		})
	}
}

func TestGlob_Module_Patterns(t *testing.T) {
	_, patterns, err := New([]string{Plugin}).Module(testApp, "src/pages/index.ts",
		`import.meta.glob(["./*.tsx", "!./two.tsx"], { eager: true })`)

	require.NoError(t, err)
	assert.Equal(t, []string{"src/pages/*.tsx", "src/pages/two.tsx"}, patterns, "what dev watches")
}

func TestGlob_Module_Errors(t *testing.T) {
	tests := map[string]struct {
		plugins []string
		code    string
		wantErr string
	}{
		"no plugin": {
			code:    `import.meta.glob("./*.tsx", { eager: true })`,
			wantErr: `src/main.ts calls import.meta.glob, which a browser does not have: add "vite-glob" to udone.plugins`,
		},
		"lazy": {
			plugins: []string{Plugin},
			code:    `import.meta.glob("./*.tsx")`,
			wantErr: "udone takes { eager: true } only for now",
		},
		"a pattern that is not a literal": {
			plugins: []string{Plugin},
			code:    "import.meta.glob(`./${dir}/*.tsx`, { eager: true })",
			wantErr: "literal patterns only",
		},
		"a bare pattern": {
			plugins: []string{Plugin},
			code:    `import.meta.glob("pages/*.tsx", { eager: true })`,
			wantErr: `the pattern "pages/*.tsx" starts with ./, ../, / or @/`,
		},
		"out of the app": {
			plugins: []string{Plugin},
			code:    `import.meta.glob("../../../x/*.md", { eager: true })`,
			wantErr: "leaves the app",
		},
		"another query": {
			plugins: []string{Plugin},
			code:    `import.meta.glob("./*.md", { query: "?inline", eager: true })`,
			wantErr: `udone takes the queries ?raw and ?url, not "?inline"`,
		},
		"a module outside src": {
			plugins: []string{Plugin},
			code:    `import.meta.glob("/content/posts/*/*.md", { eager: true })`,
			wantErr: "content/posts/en/a.md is a module outside src, which udone does not serve",
		},
		"another option": {
			plugins: []string{Plugin},
			code:    `import.meta.glob("./*.md", { eager: true, exhaustive: true })`,
			wantErr: "udone takes eager, query and import, not exhaustive",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, _, err := New(tt.plugins).Module(testApp, "src/main.ts", tt.code)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestBraces(t *testing.T) {
	assert.Equal(t, []string{"a/x.svg", "a/x.png", "a/y.svg", "a/y.png"}, braces("a/{x,y}.{svg,png}"))
	assert.Equal(t, []string{"a.b", "a.c.d", "a.c.e"}, braces("a.{b,c.{d,e}}"))
	assert.Equal(t, []string{"a/*.md"}, braces("a/*.md"))
}

func TestRelativeTo(t *testing.T) {
	assert.Equal(t, "./one.tsx", relativeTo("src/pages", "src/pages/one.tsx"))
	assert.Equal(t, "../assets/x.svg", relativeTo("src/components", "src/assets/x.svg"))
	assert.Equal(t, "../../content/a.md", relativeTo("src/lib", "content/a.md"))
	assert.Equal(t, "./src/a.ts", relativeTo(".", "src/a.ts"))
}
