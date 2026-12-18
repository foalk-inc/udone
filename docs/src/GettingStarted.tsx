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
      <p>
        udone follows semantic versioning: while it is 0.x, a change that breaks commands, flags or
        file formats raises the minor version.
      </p>

      <h2>Install</h2>
      <p>On macOS and Linux:</p>
      <CodeBlock code={install} label="Shell command" />
      <p>On Windows, in PowerShell:</p>
      <CodeBlock code={installWindows} label="PowerShell command" />
      <p>
        The installer downloads the binary for your system from the{" "}
        <a href="https://github.com/udone-dev/udone/releases">GitHub release</a>, checks it against
        the release's <code>SHA256SUMS</code>, and puts it in{" "}
        <code>~/.udone/bin</code>, adding that to your <code>PATH</code>. Set{" "}
        <code>UDONE_VERSION</code> to install a given version, such as <code>0.1.0</code>. The
        installer ends by printing the command that checks where the binary was built.
      </p>
      <p>
        udone is one binary with the Solid compiler built in. Apps need nothing else: no Node.js, no
        Deno, no Bun, and no <code>node_modules</code>.
      </p>

      <h2>Start an app</h2>
      <CodeBlock code={start} label="Shell commands" />
      <p>
        <code>new</code> writes an app from a template (<code>-template react</code>, the default,
        {" "}
        <code>preact</code> or <code>solid</code>) and runs <code>tidy</code>{" "}
        on it, which declares what <code>src</code> imports at the newest versions and writes{" "}
        <code>js.lock</code> and <code>js.importmap.json</code>. Open{" "}
        <code>http://127.0.0.1:5199/</code>; edits under <code>src</code> apply as you save.{" "}
        <code>udone build</code> writes the app as static files to <code>dist</code>.
      </p>
      <p data-since="0.6.0">
        <code>-template lit</code> and <code>-template vanilla</code> write a Lit or a plain
        TypeScript app.
      </p>

      <h2>React and Preact</h2>
      <p>
        The framework is the runtime plugin turned on in <code>package.json</code>:{" "}
        <code>solid</code>, <code>react</code>, <code>preact</code> or{" "}
        <code>hono</code>; the templates turn theirs on. Before 0.5.0 it is the package{" "}
        <code>package.json</code> declares: <code>solid-js</code>, <code>react</code> or{" "}
        <code>preact</code>. Solid TSX goes through the Solid compiler; the others through
        esbuild's automatic JSX transform.
      </p>
      <p>
        React is published as CommonJS only. Turn on the <code>commonjs</code> plugin in{" "}
        <code>package.json</code>{" "}
        and a small loader runs React's files in the browser as they are published, checked against
        their hashes.{" "}
        <span data-since="0.5.0">
          With the packages in udone's cache, <code>dev</code> serves React's files as ES modules
          instead.
        </span>{" "}
        <span>
          <code>build</code> minifies them and makes them ES modules.
        </span>{" "}
        Or turn on <code>preact-compat</code>{" "}
        instead, and code written for React runs on Preact. See{" "}
        <a href="/plugins">Plugins</a>. For Preact, and for React by default, an edit reloads the
        page.
      </p>
      <p>
        Turn on the <code>react-refresh</code>{" "}
        plugin too, and an edit to a React component keeps the page's state.
      </p>

      <h2>What an app looks like</h2>
      <CodeBlock code={app} label="Directory layout" />
      <p>
        The entry point is the module <code>index.html</code> loads, here{" "}
        <code>src/main.tsx</code>; it may be <code>.ts</code>, <code>.jsx</code> or <code>.js</code>
        too. In <code>index.html</code>, refer to your files from the app root, as in{" "}
        <code>/src/main.tsx</code>; <code>build</code> makes these URLs relative.
      </p>

      <h2>Imports</h2>
      <p>
        Your app's imports may be written as TypeScript resolves them with{" "}
        <code>moduleResolution: "bundler"</code>: without the extension (<code>./App</code>), naming
        a folder for its index file (<code>./components</code>), or from <code>src</code>:{" "}
        <code>@/lib/utils</code> is <code>src/lib/utils.ts</code> from every module, with nothing
        to declare, as shadcn/ui and Next.js write it. An import may also start at the app's root,
        as <code>/src/lib/utils</code>, as the browser takes a URL from the page. udone reads no
        other alias and no <code>tsconfig.json</code>; an import such as{" "}
        <code>~/lib/utils</code> is an error that says to write it with <code>@/</code>. A
        browser loads exactly the file an import names, so <code>dev</code> and{" "}
        <code>build</code> rewrite each one to the file it means.
        Packages are served as published.
      </p>
      <p data-since="0.5.0">
        A module may also <code>import "./index.css"</code>, as bundlers allow: the import adds the
        style sheet to the page, once however many modules import it. <code>build</code> links
        such sheets from <code>index.html</code>, so the page is styled when it first shows. A package's
        style sheet is imported the same way, as <code>import "react-day-picker/style.css"</code>, and
        its fonts and images are served beside it. A package whose own modules import its style sheet is
        not supported.
      </p>
      <p data-since="0.5.0">
        A CSS module, a file named as <code>card.module.css</code>, gives its class names:{" "}
        <code>import styles from "./card.module.css"</code>, then{" "}
        <code>{"<p className={styles.title}>"}</code>. Each name becomes the file's own, as{" "}
        <code>card_1a2b3c4d_title</code>, the same in <code>dev</code> and in a build, so two files never
        clash. Import it by default, as above: an import of one name, as{" "}
        <code>{'import { title } from "./card.module.css"'}</code>, is an error that says so.{" "}
        <code>composes</code> from another file, and Tailwind in a CSS module, are not supported.
      </p>
      <p data-since="0.5.0">
        A style sheet of yours under <code>src</code>, a CSS module too, may <code>@import</code> a
        package's sheet by its name, as <code>@import "@fontsource/inter/700.css"</code>: <code>dev</code> and{" "}
        <code>build</code> point it at the package's file. That sheet loads on its own, so a CSS
        module leaves its class names as they are, for the package's markup uses them as published.
      </p>

      <h2 data-since="0.5.0">Type errors</h2>
      <p data-since="0.5.0">
        <code>udone check</code>{" "}
        prints the app's type errors, one a line as <code>path:line:col: message</code>, and exits
        with 1 when there are any. It runs <code>udonels</code>, which holds TypeScript 7's
        compiler and which udone downloads from its own release the first time, so it needs no
        Node.js, no <code>tsconfig.json</code> and no <code>node_modules</code>, and it writes
        nothing into the app. It resolves imports as <code>dev</code> and <code>build</code>{" "}
        do, so it and the page agree on where each import leads.
      </p>
      <p data-since="0.5.0">
        <code>udone dev</code>{" "}
        checks too, in the background, and prints the errors whenever they change, as{" "}
        <code>type errors now: 2</code>{" "}
        followed by the errors: the block printed last is where the app stands. It prints the
        browsers that run the app too, whenever they change, as{" "}
        <code>Runs in Chrome 123, Edge 123, Firefox 120, Safari 17.5</code>, as{" "}
        <code>udone check -browsers</code> counts them. The page never waits for it.{" "}
        <code>-check=false</code> turns it off.
      </p>

      <h2>Types in your editor</h2>
      <p data-since="0.5.0">
        Your editor gets the app's types from <code>udonels</code>, TypeScript 7's own language
        server with what <code>udone check</code> knows: the packages' types in udone's cache, how
        your JSX compiles and <code>preact-compat</code>. The app needs no{" "}
        <code>node_modules</code> and no file of udone's for it, and the errors it shows are those{" "}
        <code>check</code> prints. Hovering over a web feature, such as{" "}
        <code>document.startViewTransition</code>, also shows its Baseline, as caniuse.com does:
        how widely it is available and the first version of each browser that supports it. So
        does hovering over the CSS of a JSX <code>style</code>, such as{" "}
        <code>containerType</code> in <code>style={"{{"}containerType: "inline-size"{"}}"}</code>,
        and over the CSS of a style sheet, or of <code>index.html</code>'s <code>{"<style>"}</code>{" "}
        and <code>style</code> attributes, and over <code>index.html</code>'s elements and
        attributes, such as <code>{"<dialog>"}</code> and <code>popover</code>, when the editor
        starts <code>udonels</code> for those files too. A
        completion notes it too, beside the name, when the feature is not yet widely available:{" "}
        <code>startViewTransition</code> comes with <code>Baseline 2025</code>, a feature not in
        every browser with <code>Limited availability</code>. udone downloads <code>udonels</code> beside itself the first
        time it checks types, so it is on your <code>PATH</code>; run <code>udone check</code>{" "}
        once. Have your editor start <code>udonels</code> with the app's directory, the one with{" "}
        <code>js.lock</code>; after <code>tidy</code> changes the packages, restart it. In
        Neovim:
      </p>
      <div data-since="0.5.0">
        <CodeBlock code={neovim} label="init.lua" />
      </div>
      <p data-since="0.6.0">
        Going to the definition of a name a package exports opens the package's file in udone's
        cache, where it is, not in an app's <code>node_modules</code>, which is not there.{" "}
        <code>udonels doc PACKAGE [SYMBOL]</code> reads the same types from the terminal: every
        export of a package with its JSDoc, or one export in full, with the members of a class,
        interface or enum; a member follows a dot, as <code>Box.get</code>. It takes the app from
        the current directory, through <code>udone env</code>.
      </p>
      <p data-since="0.5.0">
        At the top of <code>index.html</code>, a code lens says which browsers run the whole app,
        as <code>udone check -browsers</code> counts them: <code>Runs in Chrome 111, Edge 111,
        Firefox 128, Safari 16.4</code>. An editor that shows code lenses shows it as text, and
        asks for it again when you open or edit the page; in Neovim, call{" "}
        <code>vim.lsp.codelens.refresh()</code>.
      </p>
      <p data-since="0.5.0">
        udone reads no <code>tsconfig.json</code>: keep one for other tools if you like.
      </p>
      <p>
        Before 0.5.0, with <code>"udone": {"{"}"tsconfig": true{"}"}</code> in{" "}
        <code>package.json</code>, as the templates have it, udone wrote the app's{" "}
        <code>tsconfig.json</code> itself, pointing each import at its types in the cache;{" "}
        <code>tidy</code> wrote it, and <code>dev</code> kept it up to date. From 0.5.0, delete
        that file and the field; take{" "}
        <code>/tsconfig.json</code> out of <code>.gitignore</code>. An alias of{" "}
        <code>udone.compilerOptions.paths</code> other than <code>@/</code> for <code>src/</code>{" "}
        is written with <code>@/</code> instead, as <code>@/lib/utils</code>.
      </p>
    </>
  );
}
