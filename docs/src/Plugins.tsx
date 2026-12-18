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
        udone serves packages as they are published. A plugin is a departure from that, built into
        udone and turned on by name in the <code>"udone"</code> field of{" "}
        <code>package.json</code>. udone runs no third-party plugin code. A name udone does not know
        is an error.
      </p>
      <CodeBlock code={config} label="package.json" />
      <p>
        <code>tidy</code>{" "}
        names every plugin your app needs and does not have, with the import or file that needs it,
        and prints the <code>"udone"</code> field that turns them all on.
      </p>

      <h2 data-since="0.5.0">Runtimes: react, preact, solid, hono</h2>
      <p data-since="0.5.0">
        A runtime plugin says which framework your JSX is written for, and so how TSX compiles. An
        app has one at most; two are an error. <code>package.json</code>'s dependencies do not
        choose it: <code>tidy</code> writes them from the compiled app.
      </p>
      <div data-since="0.5.0">
        <CodeBlock code={runtimeConfig} label="package.json" />
      </div>
      <ul data-since="0.5.0">
        <li>
          <code>react</code> and <code>preact</code>: esbuild's automatic JSX transform, importing
          {" "}
          <code>react/jsx-runtime</code> or <code>preact/jsx-runtime</code>.
        </li>
        <li>
          <code>solid</code>: the Solid compiler built into udone.
        </li>
        <li>
          <code>hono</code>: esbuild's automatic JSX transform for Hono's{" "}
          <code>hono/jsx/dom</code>. An app that uses <code>hono/client</code>{" "}
          alone needs no runtime, or the one its JSX is written for.
        </li>
      </ul>
      <p data-since="0.5.0">
        With none, TSX only loses its types, and JSX becomes <code>React.createElement</code>{" "}
        calls. An app that imports <code>react</code>, <code>react-dom</code>,{" "}
        <code>preact</code>, <code>solid-js</code> or <code>hono/jsx</code>{" "}
        without a runtime is an error that names the plugin. Before 0.5.0 the framework was the one
        {" "}
        <code>package.json</code> declares.
      </p>
      <p data-since="0.6.0">
        Plain TypeScript and Lit need no runtime. Lit's decorators are TC39's, with{" "}
        <code>accessor</code> on a property: udone reads no <code>experimentalDecorators</code>.
      </p>

      <h2>commonjs</h2>
      <p>
        Runs CommonJS packages, React among them, in the browser as they are published.{" "}
        <code>tidy</code>{" "}
        records each CommonJS file with its hash, and where each <code>require</code>{" "}
        in it leads. In the page, a small loader fetches those files from the CDN or the cache with
        that integrity and runs them, giving each its <code>module</code>, <code>exports</code> and
        {" "}
        <code>require</code>. Each import of such a package points at a few lines of ES module that
        udone writes, which export what the CommonJS module exports.
      </p>
      <p>
        The loader runs the files with{" "}
        <code>new Function</code>, so a Content Security Policy must allow <code>unsafe-eval</code>
        {" "}
        for now.
      </p>
      <p data-since="0.5.0">
        From 0.5.0, the loader runs each file as a script from a <code>blob:</code>{" "}
        URL instead, after checking its integrity, so a Content Security Policy needs{" "}
        <code>blob:</code> in <code>script-src</code>, not <code>unsafe-eval</code>.
      </p>
      <p data-since="0.5.0">
        In <code>dev</code>, with the packages in udone's cache, a CommonJS file that starts with
        {" "}
        <code>"use strict"</code>, as React's do, and requires only files that do too, is an ES
        module of its own instead, as in a build, at a URL the browser may keep. The browser keeps
        the code it compiled from it as well, so a reload does not compile React again: a reload of
        the React counter shows the page in about 76 ms instead of 128. The URL changes each time
        {" "}
        <code>dev</code>{" "}
        starts. Other files, and the packages <code>dev</code>{" "}
        takes from the CDN, still go through the loader.
      </p>
      <p>
        <code>build</code>{" "}
        needs no loader: it writes each CommonJS file as an ES module that runs the file's code, with
        the same <code>module</code>, <code>exports</code>, <code>require</code> and{" "}
        <code>process</code>, when something first requires it, and that imports the files it can
        require. Files that only pass on another file's exports once <code>NODE_ENV</code>{" "}
        is production, such as <code>react/index.js</code>, are left out. A file that does not start
        with <code>"use strict"</code> still runs through <code>new Function</code>, since a module
        is always strict, so only such a file needs <code>unsafe-eval</code> in a built page.
      </p>
      <p data-since="0.5.0">
        In a build, an import of a CommonJS file, such as <code>react-dom/client</code>, points
        straight at that file's module, with no module of udone's between: it runs the file's code
        when the page imports it, as the wrapper did, and exports what the wrapper would. When
        another file requires it too, as <code>react-dom</code> requires <code>react</code>, its
        code runs when the first module that imports it runs, a moment before that require. The
        CommonJS files that only one such module reaches, and only through files of its own
        package, are written into it rather than as files of their own, so{" "}
        <code>react-dom/client</code> is one request, not four; each file's code still runs when it
        is first required.
      </p>

      <h2>preact-compat</h2>
      <p>
        Resolves <code>react</code> and <code>react-dom</code> to{" "}
        <code>preact/compat</code>, so code and libraries written for React run on Preact, with no
        CommonJS at all. <code>preact</code>{" "}
        must be declared, and TSX compiles for Preact.{" "}
        <span data-since="0.5.0">
          It works on the <code>preact</code> runtime, which must be on too.
        </span>{" "}
        Features preact/compat lacks, such as{" "}
        <code>useOptimistic</code>, are missing; use React with the <code>commonjs</code>{" "}
        plugin when you need them. A library that also uses a CommonJS package needs{" "}
        <code>commonjs</code> beside it.
      </p>

      <h2>react-refresh</h2>
      <p>
        Keeps React state across edits in <code>dev</code>, as React Fast Refresh does. The
        development build of each module registers its components with the runtime of the{" "}
        <code>react-refresh</code> package, which <code>tidy</code> adds to{" "}
        <code>package.json</code>{" "}
        and the page loads through the import map like any other package. Nothing runs on your
        machine, and <code>build</code> leaves it out. <code>react</code>{" "}
        must be declared, and the runtime is CommonJS, so <code>commonjs</code> is needed too.{" "}
        <span data-since="0.5.0">
          It works on the <code>react</code> runtime, which must be on too.
        </span>
      </p>
      <p>
        udone finds components without Babel, so it knows less than Babel would. A component is a
        top-level function, or a <code>const</code> set to a function, <code>memo</code> or{" "}
        <code>forwardRef</code>, whose name starts with a capital letter. A module is updated in
        place only if all it exports are components; an edit to any other module reloads the page.
        When the hooks a module calls change, its components mount again and lose their state,
        rather than keep state that no longer fits. Every hook call in the module counts, so a hook
        added to one component resets the others of that module too.
      </p>

      <h2>tailwind</h2>
      <p>
        Compiles the style sheets under <code>src</code> that import Tailwind CSS, in{" "}
        <code>dev</code> and in <code>build</code>: directly, or through a sheet of your own that
        they <code>@import</code>, such as <code>./theme.css</code>.
      </p>
      <div>
        <CodeBlock code={tailwindConfig} label="package.json" />
        <CodeBlock code={tailwindStyles} label="src/app.css" />
      </div>
      <p>
        udone runs Tailwind's standalone executable of the version in <code>js.lock</code>. The first{" "}
        <code>dev</code> or <code>build</code>{" "}
        downloads it from Tailwind's GitHub release into udone's cache, about 100 MB, once for all
        your apps. <code>js.importmap.json</code>{" "}
        records the hash of the executable for each system, and one that does not match is not run.
      </p>
      <p data-since="0.5.0">
        <code>dev</code> keeps Tailwind running in its watch mode, one for each sheet the page loads,
        so a style reaches the page within about a tenth of a second of a save, and only when the
        classes changed. While Tailwind downloads, the page and its modules load; only the style
        sheets wait. Where the file system does not report changes, as for an app on Windows' drive
        under WSL, <code>dev</code> notices and has Tailwind poll.
      </p>
      <p>
        A style sheet can import another package's CSS, such as <code>tw-animate-css</code>, once it
        is in <code>package.json</code>. Tailwind is given only the CSS of your packages, so{" "}
        <code>@plugin</code> cannot load a package's JavaScript; the plugins built into Tailwind's
        executable (<code>@tailwindcss/forms</code>, <code>typography</code> and{" "}
        <code>aspect-ratio</code>) work. A <code>@plugin</code> or <code>@config</code>{" "}
        file of your own app runs as Tailwind would run it. Tailwind 3 is not supported.
      </p>

      <h2>vite-env</h2>
      <p>
        Gives your modules <code>import.meta.env</code>{" "}
        as Vite defines it; a browser has none. <code>dev</code> and <code>build</code>{" "}
        write in the values of the variables whose names start with <code>VITE_</code>, from{" "}
        <code>.env</code>, <code>.env.local</code>, <code>.env.[mode]</code> and{" "}
        <code>.env.[mode].local</code>, a later file winning, and from the environment, which wins
        over them all. The mode is <code>development</code> in <code>dev</code> and{" "}
        <code>production</code> in <code>build</code>, and <code>MODE</code>, <code>DEV</code>,{" "}
        <code>PROD</code>, <code>SSR</code> and <code>BASE_URL</code>{" "}
        are there too. Only your app's modules are rewritten; packages are served as published.
      </p>
      <p>
        The values end up in code that anyone can read, so put no secret in a <code>VITE_</code>
        {" "}
        variable. <code>build</code>{" "}
        warns of a name your app reads that has no value. <code>${"{NAME}"}</code>{" "}
        is not expanded in <code>.env</code> files.
      </p>
      <p>
        Without the plugin, a module that reads <code>import.meta.env</code>{" "}
        is an error. The web's own ways need no plugin: settings that never change can be the
        exports of a module of your own, such as <code>src/config.ts</code>, and settings that
        change with where the app runs can be fetched when it starts, from a file such as{" "}
        <code>/config.json</code>, which lets one build serve them all.
      </p>
    </>
  );
}
