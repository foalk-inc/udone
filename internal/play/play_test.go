package play_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/play"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuilder_Build_React(t *testing.T) {
	resp := new(play.Builder).Build(t.Context(), play.Request{
		Framework: "react",
		Files: map[string]string{
			"main.tsx": `import { createRoot } from "react-dom/client";
import { Hello } from "./Hello.tsx";
import "./style.css";
createRoot(document.getElementById("root")!).render(<Hello name="udone" />);`,
			"Hello.tsx": `export function Hello(props: { name: string }) { return <h1>{props.name}</h1>; }`,
			"style.css": `h1 { color: #111; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["main.tsx"], `"@play/Hello.tsx"`)
	assert.Contains(t, resp.Compiled["main.tsx"], `"@play/style.css"`)
	assert.Contains(t, resp.Compiled["main.tsx"], `jsxDEV`)
	assert.Contains(t, resp.HTML, `<script type="importmap">`)
	assert.Contains(t, resp.HTML, `"@udone/cjs.js":"data:text/javascript;base64,`)
	assert.Contains(t, resp.HTML, `"react":"data:text/javascript;base64,`)
	assert.Contains(t, resp.HTML, `sha384-`)
	assert.Contains(t, resp.HTML, `"@play/style.css":"data:text/javascript;base64,`)
	assert.Contains(t, resp.ImportMap, `"/@udone/cjs/react.js"`)
}

func TestBuilder_Build_Preact(t *testing.T) {
	resp := new(play.Builder).Build(t.Context(), play.Request{
		Framework: "preact",
		Files: map[string]string{
			"main.tsx": `import { render } from "preact";
import { Msg } from "./Msg";
render(<Msg />, document.getElementById("root")!);`,
			"Msg.tsx": `export function Msg() { return <p>hi</p>; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["main.tsx"], `"@play/Msg.tsx"`)
	assert.Contains(t, resp.Compiled["main.tsx"], `preact/jsx-dev-runtime`)
	assert.NotContains(t, resp.HTML, `"@udone/cjs.js"`)
	assert.Contains(t, resp.HTML, `"preact":"https://cdn.jsdelivr.net/npm/preact@`)
}

func TestBuilder_Build_Solid(t *testing.T) {
	resp := new(play.Builder).Build(t.Context(), play.Request{
		Framework: "solid",
		Files: map[string]string{
			"main.tsx":  `// raw tsx ignored when precompiled is supplied`,
			"helper.ts": `export const label: string = "Solid 2.0";`,
		},
		Precompiled: map[string]string{
			"main.tsx": `import { render } from "@solidjs/web";
import { label } from "./helper.ts";
const msg: string = label;
render(() => msg, document.getElementById("root")!);`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["main.tsx"], `"@play/helper.ts"`)
	assert.NotContains(t, resp.Compiled["main.tsx"], `: string`)
	assert.NotContains(t, resp.Compiled["main.tsx"], `import.meta.hot`)
	assert.Contains(t, resp.Compiled["helper.ts"], `export const label = "Solid 2.0";`)
	assert.Contains(t, resp.HTML, `<link rel="modulepreload" href="https://cdn.jsdelivr.net/npm/solid-js@`)
	assert.Contains(t, resp.HTML, `integrity="sha384-`)
}

func TestBuilder_Build_Errors(t *testing.T) {
	t.Run("resolves .js import to .tsx source", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "react",
			Files: map[string]string{
				"main.tsx":     `import { TaskItem } from "./TaskItem.js"; export default TaskItem;`,
				"TaskItem.tsx": `export function TaskItem() { return <li />; }`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/TaskItem.tsx"`)
	})

	t.Run("syntax error", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "react",
			Files:     map[string]string{"main.tsx": `export const x = <;`},
		})
		assert.False(t, resp.OK)
		assert.NotEmpty(t, resp.Error)
	})

	t.Run("missing relative import", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "preact",
			Files:     map[string]string{"main.tsx": `import "./missing.tsx";`},
		})
		assert.False(t, resp.OK)
		assert.Contains(t, resp.Error, "cannot find")
	})

	t.Run("missing entry", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "react",
			Files:     map[string]string{"other.tsx": `export const a = 1;`},
		})
		assert.False(t, resp.OK)
		assert.Contains(t, resp.Error, "entry file")
	})

	t.Run("invalid framework", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "vue",
			Files:     map[string]string{"main.tsx": `export const a = 1;`},
		})
		assert.False(t, resp.OK)
		assert.Contains(t, resp.Error, "unknown framework")
	})

	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		resp := new(play.Builder).Build(ctx, play.Request{
			Framework: "react",
			Files:     map[string]string{"main.tsx": `export const a = 1;`},
		})
		assert.False(t, resp.OK)
	})

	t.Run("ignores relative import text in comments and strings", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "react",
			Files: map[string]string{
				"main.tsx": `// copied from "./missing.tsx"
/* import "./also-missing.tsx" */
export const msg = 'Load from "./missing.json"';
export const tpl = ` + "`" + `import("./nope.js")` + "`" + `;`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.NotContains(t, resp.Compiled["main.tsx"], `"@play/`)
		assert.Contains(t, resp.Compiled["main.tsx"], `./missing.json`)
	})

	t.Run("rejects importing non-mappable package.json or index.html", func(t *testing.T) {
		for _, target := range []string{"./package.json", "./index.html"} {
			resp := new(play.Builder).Build(t.Context(), play.Request{
				Framework: "react",
				Files: map[string]string{
					"index.html":   `<!doctype html><html><body><div id="root"></div><script type="module" src="/main.tsx"></script></body></html>`,
					"package.json": `{"private":true}`,
					"main.tsx":     `import x from "` + target + `"; console.log(x);`,
				},
			})
			assert.False(t, resp.OK)
			assert.Contains(t, resp.Error, "cannot find")
		}
	})
}

func TestBuilder_Build_EscapesClosingTags(t *testing.T) {
	resp := new(play.Builder).Build(t.Context(), play.Request{
		Framework: "preact",
		Files: map[string]string{
			"index.html":      `<!doctype html><html><head><!-- importmap --><link rel="stylesheet" href="/style.css"></head><body><div id="root"></div><script type="module" src="/main.tsx"></script></body></html>`,
			"main.tsx":        `export const s = "</script>";`,
			"a</script>b.tsx": `export const x = 1;`,
			"style.css":       `/* </style> */ body { margin: 0; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.HTML, `\u003c/script\u003e`)
	assert.NotContains(t, resp.HTML, `"@play/a</script>b.tsx"`)
	assert.NotContains(t, resp.HTML, `/* </style> */`)
	assert.Contains(t, resp.HTML, `<\/style>`)
}

func TestBuilder_Build_NestedProjectWithIndexHTML(t *testing.T) {
	resp := new(play.Builder).Build(t.Context(), play.Request{
		Framework: "react",
		Files: map[string]string{
			"index.html": `<!doctype html>
<html>
  <head>
    <meta charset="utf-8" />
    <title>Custom Play Title</title>
    <link rel="stylesheet" href="/src/style.css" />
    <!-- importmap -->
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>`,
			"package.json": `{"private":true,"dependencies":{"react":"^19.3.1"}}`,
			"src/main.tsx": `import { createRoot } from "react-dom/client";
import App from "./App.tsx";
createRoot(document.getElementById("root")!).render(<App />);`,
			"src/App.tsx": `import { TaskItem } from "./components/TaskItem.tsx";
import type { Task } from "./types.ts";
export default function App() {
  const t: Task = { id: 1, text: "nested", done: false };
  return <ul><TaskItem task={t} /></ul>;
}`,
			"src/types.ts": `export type Task = { id: number; text: string; done: boolean };`,
			"src/components/TaskItem.tsx": `import type { Task } from "../types.ts";
export function TaskItem({ task }: { task: Task }) { return <li>{task.text}</li>; }`,
			"src/style.css": `body { margin: 0; }`,
		},
	})
	require.True(t, resp.OK, resp.Error)
	assert.Contains(t, resp.Compiled["src/main.tsx"], `"@play/src/App.tsx"`)
	assert.Contains(t, resp.Compiled["src/App.tsx"], `"@play/src/components/TaskItem.tsx"`)
	assert.Contains(t, resp.HTML, `<title>Custom Play Title</title>`)
	assert.Contains(t, resp.HTML, `<style data-file="src/style.css">body { margin: 0; }</style>`)
	assert.NotContains(t, resp.HTML, `<link rel="stylesheet" href="/src/style.css"`)
	assert.NotContains(t, resp.HTML, `<!-- importmap -->`)
	assert.Contains(t, resp.HTML, `import("@play/src/main.tsx")`)
}

func TestImportMapsMatchDemos(t *testing.T) {
	for _, fw := range []string{"react", "preact", "solid"} {
		t.Run(fw, func(t *testing.T) {
			embedded, err := os.ReadFile(filepath.Join("importmaps", fw+".json"))
			require.NoError(t, err)
			demo, err := os.ReadFile(filepath.Join("..", "..", "demos", fw, "js.importmap.json"))
			require.NoError(t, err)
			assert.Equal(t, demo, embedded, "internal/play/importmaps/%s.json must match demos/%s/js.importmap.json", fw, fw)
		})
	}
}

func TestBuilder_Build_ResolverAndAssets(t *testing.T) {
	t.Run("nested template literals and regex literals do not confuse import rewriting", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "preact",
			Files: map[string]string{
				"main.tsx": `import { x } from "./dep";
export const re1 = /'/;
export const re2 = /https?:\/\//;
export const tpl = ` + "`outer ${`inner ${'import \"./nope\"'}`} end`" + `;
console.log(x, re1, re2, tpl);`,
				"dep.ts": `export const x = 42;`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/dep.ts"`)
	})

	t.Run("resolves dotted stems, directory index, .mjs, and .jsx to .tsx", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "preact",
			Files: map[string]string{
				"main.tsx": `import { ping } from "./api.client";
import { Box } from "./components";
import { util } from "./util.mjs";
import { Card } from "./Card.jsx";
console.log(ping, Box, util, Card);`,
				"api.client.ts":        `export const ping = 1;`,
				"components/index.tsx": `export const Box = () => <div />;`,
				"util.mjs":             `export const util = 2;`,
				"Card.tsx":             `export const Card = () => <span />;`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/api.client.ts"`)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/components/index.tsx"`)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/util.mjs"`)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/Card.tsx"`)
	})

	t.Run("json import requires with type json", func(t *testing.T) {
		bad := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "preact",
			Files: map[string]string{
				"main.tsx":  `import data from "./data.json"; console.log(data);`,
				"data.json": `{"ok":true}`,
			},
		})
		assert.False(t, bad.OK)
		assert.Contains(t, bad.Error, `with { type: "json" }`)

		good := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "preact",
			Files: map[string]string{
				"main.tsx":  `import data from "./data.json" with { type: "json" }; console.log(data);`,
				"data.json": `{"ok":true}`,
			},
		})
		require.True(t, good.OK, good.Error)
		assert.Contains(t, good.Compiled["main.tsx"], `"@play/data.json"`)
		assert.Contains(t, good.HTML, `"@play/data.json":"data:application/json;base64,`)
	})

	t.Run("css side-effect module, with type css, and unreferenced css", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "preact",
			Files: map[string]string{
				"main.tsx": `import "./extra.css";
import sheet from "./theme.css" with { type: "css" };
console.log(sheet);`,
				"extra.css":  `.a { color: red; }`,
				"theme.css":  `.b { color: blue; }`,
				"unused.css": `.c { color: green; }`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play/extra.css"`)
		assert.Contains(t, resp.Compiled["main.tsx"], `"@play-css/theme.css"`)
		assert.Contains(t, resp.HTML, `"@play-css/theme.css":"data:text/css;base64,`)
		assert.NotContains(t, resp.HTML, `unused.css`)
	})

	t.Run("css containing html markers does not break importmap injection", func(t *testing.T) {
		resp := new(play.Builder).Build(t.Context(), play.Request{
			Framework: "preact",
			Files: map[string]string{
				"index.html": `<!doctype html><html><head><!-- importmap --><link rel="stylesheet" href="/evil.css"></head><body><div id="root"></div><script type="module" src="/main.tsx"></script></body></html>`,
				"main.tsx":   `export const ok = true;`,
				"evil.css":   `/* </head> <!-- importmap --> */ body { color: #000; }`,
			},
		})
		require.True(t, resp.OK, resp.Error)
		assert.Contains(t, resp.HTML, `<script type="importmap">`)
		assert.Contains(t, resp.HTML, `<style data-file="evil.css">/* </head> <!-- importmap --> */ body { color: #000; }</style></head>`)
	})
}

func TestBuilder_Build_AfterEdit(t *testing.T) {
	main := `import { createRoot } from "react-dom/client";
import App from "./App";
import "./style.css";
createRoot(document.getElementById("root")!).render(<App />);`
	app := `export default () => <h1>a</h1>;`
	tests := map[string]struct {
		before, after play.Request
	}{
		"one file edited": {
			before: play.Request{Framework: "react", Files: map[string]string{"main.tsx": main, "App.tsx": app, "style.css": `h1 {}`}},
			after:  play.Request{Framework: "react", Files: map[string]string{"main.tsx": main, "App.tsx": `export default () => <h1>b</h1>;`, "style.css": `h1 {}`}},
		},
		"an import of an unchanged file leads elsewhere": {
			before: play.Request{Framework: "react", Files: map[string]string{"main.tsx": main, "App.tsx": app, "style.css": `h1 {}`}},
			after:  play.Request{Framework: "react", Files: map[string]string{"main.tsx": main, "App/index.tsx": app, "style.css": `h1 {}`}},
		},
		"an import of an unchanged file is gone": {
			before: play.Request{Framework: "react", Files: map[string]string{"main.tsx": main, "App.tsx": app, "style.css": `h1 {}`}},
			after:  play.Request{Framework: "react", Files: map[string]string{"main.tsx": main, "style.css": `h1 {}`}},
		},
		"the framework changed": {
			before: play.Request{Framework: "react", Files: map[string]string{"main.tsx": `export const a = <b />;`}},
			after:  play.Request{Framework: "preact", Files: map[string]string{"main.tsx": `export const a = <b />;`}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var b play.Builder
			first := b.Build(t.Context(), tt.before)
			require.True(t, first.OK, first.Error)
			want := new(play.Builder).Build(t.Context(), tt.after)
			assert.Equal(t, want, b.Build(t.Context(), tt.after))
		})
	}
}
