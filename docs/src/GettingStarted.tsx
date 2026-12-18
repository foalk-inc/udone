import CodeBlock from "./components/CodeBlock.tsx";

const install = `curl -fsSL https://udone.dev/install.sh | sh`;

const installWindows = `irm https://udone.dev/install.ps1 | iex`;

const start = `udone new my-app
cd my-app
udone dev`;

const app = `my-app/
├── index.html          <!-- importmap --> marks where the import map goes
├── package.json        dependencies
├── js.lock             locked versions
├── js.importmap.json   where each import points, and a hash per file
└── src/
    ├── main.tsx        entry point
    ├── Counter.tsx
    ├── Label.tsx
    └── style.css`;

const imports = `import { Counter } from "./Counter";      // no extension
import { cn } from "@/lib/utils";          // src/lib/utils.ts
import "./style.css";                      // adds the sheet to the page
import styles from "./card.module.css";    // a CSS module's class names`;

const neovim = `vim.lsp.config("udonels", {
  -- udonels takes the app's directory, where js.lock is.
  cmd = function(dispatchers, config)
    return vim.lsp.rpc.start({ "udonels", config.root_dir }, dispatchers)
  end,
  filetypes = { "typescript", "typescriptreact", "javascript", "javascriptreact", "css", "html" },
  root_markers = { "js.lock" },
})
vim.lsp.enable("udonels")`;

export default function GettingStarted() {
  return (
    <>
      <h2>Install</h2>
      <p>On macOS and Linux:</p>
      <CodeBlock code={install} label="Shell command" />
      <p>On Windows, in PowerShell:</p>
      <CodeBlock code={installWindows} label="PowerShell command" />
      <p>
        The installer puts one binary in <code>~/.udone/bin</code>, checked against the{" "}
        <a href="https://github.com/udone-dev/udone/releases">release</a>'s{" "}
        <code>SHA256SUMS</code>. Set <code>UDONE_VERSION</code>, such as <code>0.1.0</code>, for
        another version. Apps need no Node.js, Deno, Bun or <code>node_modules</code>. While udone
        is 0.x, a breaking change raises the minor version.
      </p>

      <h2>Start an app</h2>
      <CodeBlock code={start} label="Shell commands" />
      <p>
        Open <code>http://127.0.0.1:5199/</code>; edits under <code>src</code> apply as you save.{" "}
        <code>udone build</code> writes static files to <code>dist</code>. The template is{" "}
        <code>react</code> by default; <code>-template</code> also takes <code>preact</code> and{" "}
        <code>solid</code>
        <span data-since="0.6.0">
          , <code>lit</code> and <code>vanilla</code>
        </span>
        .
      </p>

      <h2>React and Preact</h2>
      <p>
        The framework is the runtime plugin in <code>package.json</code>: <code>solid</code>,{" "}
        <code>react</code>, <code>preact</code> or <code>hono</code>. React also needs the{" "}
        <code>commonjs</code> plugin, since it is published as CommonJS, and{" "}
        <code>react-refresh</code> keeps component state across edits; without it, an edit reloads
        the page. See <a href="/plugins">Plugins</a>.
      </p>

      <h2>What an app looks like</h2>
      <CodeBlock code={app} label="Directory layout" />
      <p>
        The entry point is the module <code>index.html</code> loads. Refer to files from the app
        root, as <code>/src/main.tsx</code>; <code>build</code> makes these URLs relative.
      </p>

      <h2>Imports</h2>
      <p>
        Imports resolve as TypeScript's <code>moduleResolution: "bundler"</code>: without the
        extension, a folder for its index file, <code>@/</code> for <code>src/</code>, or from the
        app root as <code>/src/lib/utils</code>. No other alias is read, and no{" "}
        <code>tsconfig.json</code>.
      </p>
      <CodeBlock code={imports} label="src/App.tsx" />
      <p data-since="0.5.0">
        A style sheet is added to the page once, however many modules import it; a package's works
        the same, as <code>import "react-day-picker/style.css"</code>, and a sheet may{" "}
        <code>@import</code> a package's by name. A CSS module's class names become the file's
        own, as <code>card_1a2b3c4d_title</code>; import it by default, not by name.{" "}
        <code>composes</code> from another file, Tailwind in a CSS module, and a package whose
        modules import their own style sheet are not supported.
      </p>

      <h2 data-since="0.5.0">Type errors</h2>
      <p data-since="0.5.0">
        <code>udone check</code> prints type errors as <code>path:line:col: message</code> and
        exits with 1 when there are any. It uses <code>udonels</code>, TypeScript 7's compiler,
        which udone downloads the first time; no Node.js, <code>tsconfig.json</code> or{" "}
        <code>node_modules</code>. <code>udone dev</code> checks in the background and prints the
        errors when they change, along with the browsers that run the app;{" "}
        <code>-check=false</code> turns that off.
      </p>

      <h2>Types in your editor</h2>
      <p data-since="0.5.0">
        Point your editor's language server at <code>udonels</code>, started with the app's
        directory (the one with <code>js.lock</code>); run <code>udone check</code> once so it is
        on your <code>PATH</code>, and restart it after <code>tidy</code> changes packages. It
        shows the errors <code>check</code> prints, and on hover the Baseline of a web feature
        (in code, CSS and <code>index.html</code>): which browsers support it, and from which
        version. At the top of <code>index.html</code>, a code lens says which browsers run the
        whole app. In Neovim:
      </p>
      <div data-since="0.5.0">
        <CodeBlock code={neovim} label="init.lua" />
      </div>
      <p data-since="0.6.0">
        Go to definition opens a package's file in udone's cache. <code>udonels doc PACKAGE
        [SYMBOL]</code> prints a package's exports with their JSDoc in the terminal; a member
        follows a dot, as <code>Box.get</code>.
      </p>
      <p data-since="0.5.0">
        Moving an app from 0.4: delete the <code>tsconfig.json</code> udone wrote and{" "}
        <code>"tsconfig": true</code> in <code>package.json</code>; <code>tidy</code> names
        what is left.
      </p>
    </>
  );
}
