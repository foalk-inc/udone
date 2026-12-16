// Package app writes React apps of a given size for the benchmarks: the same
// source for udone and for Vite.
package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/foalk-inc/udone/bench/internal/lab"
)

// fanOut is how many components each one renders: a tree a few levels deep,
// as real apps are, not one long chain.
const fanOut = 4

// Generate replaces the src of the app in dir with modules components in a
// tree under src/c, each with its own state, rendered from src/main.tsx. It
// keeps src/style.css.
func Generate(dir string, modules int) error {
	if modules < 1 {
		return fmt.Errorf("an app needs a module, not %d", modules)
	}
	src := filepath.Join(dir, "src")
	for _, name := range []string{"Counter.tsx", "main.tsx"} {
		if err := os.Remove(filepath.Join(src, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Join(src, "c"), 0o755); err != nil {
		return err
	}
	main := `import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import C0 from "./c/C0.tsx";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <C0 />
  </StrictMode>,
);
`
	if err := os.WriteFile(filepath.Join(src, "main.tsx"), []byte(main), 0o644); err != nil {
		return err
	}
	for i := range modules {
		if err := os.WriteFile(filepath.Join(src, "c", fmt.Sprintf("C%d.tsx", i)), []byte(component(i, modules)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// component is the source of component i of n.
func component(i, n int) string {
	var imports, children strings.Builder
	imports.WriteString("import { useState } from \"react\";\n")
	for c := i*fanOut + 1; c <= i*fanOut+fanOut && c < n; c++ {
		fmt.Fprintf(&imports, "import C%d from \"./C%d.tsx\";\n", c, c)
		fmt.Fprintf(&children, "      <C%d />\n", c)
	}
	return fmt.Sprintf(`%s
type Props = { label?: string };

export default function C%[2]d(props: Props) {
  const [count, setCount] = useState(%[2]d);
  return (
    <div className="c">
      <button type="button" onClick={() => setCount((c) => c + 1)}>
        {props.label ?? "C%[2]d"}: {count}
      </button>
%[3]s    </div>
  );
}
`, imports.String(), i, children.String())
}

// Ready copies the React counter for udone (examples/react) and for Vite
// (bench/worktree/vite-react) below dir, as git would check them out,
// replaces their source with a generated app if modules is above 0, and
// readies both alike before anything is timed: udone's packages fetched into
// cache, Vite's installed by npm. It returns the two apps.
func Ready(ctx context.Context, root, dir, bin, wasm, cache string, modules int) (udoneApp, viteApp string, err error) {
	udoneApp, viteApp = filepath.Join(dir, "udone-app"), filepath.Join(dir, "vite-app")
	if err := os.CopyFS(udoneApp, os.DirFS(filepath.Join(root, "examples", "react"))); err != nil {
		return "", "", err
	}
	if err := os.CopyFS(viteApp, os.DirFS(filepath.Join(root, "bench", "worktree", "vite-react"))); err != nil {
		return "", "", err
	}
	if modules > 0 {
		for _, app := range []string{udoneApp, viteApp} {
			if err := Generate(app, modules); err != nil {
				return "", "", err
			}
		}
	}
	if _, err := lab.Output(ctx, root, bin, "tidy", "-wasm", wasm, "-cache", cache, udoneApp); err != nil {
		return "", "", err
	}
	if _, err := lab.Output(ctx, viteApp, "npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund"); err != nil {
		return "", "", err
	}
	return udoneApp, viteApp, nil
}

// Change edits the text one component shows in the app at dir, as a change
// that is then deployed would: the counter's heading, or with modules above 0
// the label of the last generated component, a leaf. Both tools' apps get the
// same edit.
func Change(dir string, modules int) error {
	file := filepath.Join(dir, "src", "Counter.tsx")
	old, changed := "<h1>{props.title}</h1>", "<h1>{props.title} (new)</h1>"
	if modules > 0 {
		name := fmt.Sprintf("C%d", modules-1)
		file = filepath.Join(dir, "src", "c", name+".tsx")
		old, changed = `"`+name+`"`, `"`+name+` (new)"`
	}
	src, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if strings.Count(string(src), old) != 1 {
		return fmt.Errorf("%s does not have %s once", file, old)
	}
	return os.WriteFile(file, []byte(strings.Replace(string(src), old, changed, 1)), 0o644)
}
