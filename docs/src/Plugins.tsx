import CodeBlock from "./components/CodeBlock.tsx";

const config = `{
  "dependencies": { "lodash": "^4.17.21" },
  "udone": { "plugins": ["commonjs"] }
}`;

const runtimeConfig = `{
  "udone": { "plugins": ["commonjs", "react", "react-refresh"] }
}`;

const tailwindConfig = `{
  "devDependencies": { "tailwindcss": "^4" },
  "udone": { "plugins": ["tailwind"] }
}`;

const tailwindStyles = `@import "tailwindcss";`;

export default function Plugins() {
  return (
    <>
      <p>
        udone serves packages as they are published. A plugin changes that in a named way: it is
        built into udone and turned on in the <code>"udone"</code> field of{" "}
        <code>package.json</code>. udone runs no third-party plugin code, and an unknown name is an
        error. <code>tidy</code> names every plugin your app needs and prints the field that turns
        them on.
      </p>
      <CodeBlock code={config} label="package.json" />

      <h2 data-since="0.5.0">Runtimes: react, preact, solid, hono</h2>
      <p data-since="0.5.0">
        The runtime says which framework your JSX is for. An app has one at most.
      </p>
      <div data-since="0.5.0">
        <CodeBlock code={runtimeConfig} label="package.json" />
      </div>
      <ul data-since="0.5.0">
        <li>
          <code>react</code>, <code>preact</code> and <code>hono</code> (for{" "}
          <code>hono/jsx/dom</code>): esbuild's automatic JSX transform.
        </li>
        <li>
          <code>solid</code>: the Solid compiler built into udone.
        </li>
        <li>
          None: TSX only loses its types. Importing <code>react</code>, <code>preact</code>,{" "}
          <code>solid-js</code> or <code>hono/jsx</code> without its runtime is an error that names
          the plugin.
        </li>
      </ul>
      <p data-since="0.6.0">
        Plain TypeScript and Lit need no runtime. Decorators are TC39's: write{" "}
        <code>@property() accessor count = 0</code>.
      </p>

      <h2>commonjs</h2>
      <p>
        Runs CommonJS packages, React among them. In <code>dev</code>, a small loader in the page
        fetches each file with its hash and runs it;{" "}
        <span data-since="0.5.0">
          with the packages in the cache, strict files are served as ES modules instead.
        </span>{" "}
        <code>build</code> needs no loader: it writes each CommonJS file as an ES module and leaves
        out files that only re-export once <code>NODE_ENV</code> is production.
      </p>
      <p data-since="0.5.0">
        Content Security Policy: the loader needs <code>blob:</code> in <code>script-src</code>. In
        a built page, only a file that does not start with <code>"use strict"</code> needs{" "}
        <code>unsafe-eval</code>.
      </p>

      <h2>preact-compat</h2>
      <p>
        Resolves <code>react</code> and <code>react-dom</code> to <code>preact/compat</code>, so
        React code and libraries run on Preact without CommonJS. Needs <code>preact</code> declared
        <span data-since="0.5.0">
          {" "}and the <code>preact</code> runtime on
        </span>
        . What preact/compat lacks, such as <code>useOptimistic</code>, is missing, and a library
        that uses a CommonJS package needs <code>commonjs</code> too.
      </p>

      <h2>react-refresh</h2>
      <p>
        Keeps React state across edits in <code>dev</code>, as React Fast Refresh does.{" "}
        <code>tidy</code> adds the <code>react-refresh</code> package; <code>build</code> leaves it
        out. Needs <code>commonjs</code>
        <span data-since="0.5.0">
          {" "}and the <code>react</code> runtime
        </span>
        .
      </p>
      <p>
        A component is a top-level function, or a <code>const</code> set to a function,{" "}
        <code>memo</code> or <code>forwardRef</code>, whose name starts with a capital letter. A
        module updates in place only if it exports nothing but components; otherwise the page
        reloads. When a module's hook calls change, its components remount and lose their state.
      </p>

      <h2>tailwind</h2>
      <p>
        Compiles the style sheets under <code>src</code> that import Tailwind CSS, directly or
        through a sheet of your own, in <code>dev</code> and <code>build</code>.
      </p>
      <div>
        <CodeBlock code={tailwindConfig} label="package.json" />
        <CodeBlock code={tailwindStyles} label="src/app.css" />
      </div>
      <p>
        udone runs Tailwind's standalone executable of the locked version, downloaded once into
        the cache (about 100 MB) and checked against a recorded hash. Tailwind's built-in plugins
        (forms, typography, aspect-ratio) and your own <code>@plugin</code> or{" "}
        <code>@config</code> files work; a package's JavaScript plugin does not. Tailwind 3 is not
        supported.
      </p>

      <h2>vite-env</h2>
      <p>
        Gives your modules <code>import.meta.env</code> as Vite defines it: the{" "}
        <code>VITE_</code> variables from <code>.env</code>, <code>.env.local</code>,{" "}
        <code>.env.[mode]</code>, <code>.env.[mode].local</code> and the environment, which wins,
        plus <code>MODE</code>, <code>DEV</code>, <code>PROD</code>, <code>SSR</code> and{" "}
        <code>BASE_URL</code>. The mode is <code>development</code> in <code>dev</code> and{" "}
        <code>production</code> in <code>build</code>.
      </p>
      <p>
        The values end up in code anyone can read: put no secret in them.{" "}
        <code>build</code> warns of a name with no value; <code>${"{NAME}"}</code> is not
        expanded. Without the plugin, reading <code>import.meta.env</code> is an error.
      </p>
    </>
  );
}
