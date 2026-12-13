import CodeBlock from "./components/CodeBlock.tsx";

const marker = `<head>
  <!-- importmap -->
  <script type="module" src="/src/main.tsx"></script>
</head>`;

export default function FromVite() {
  return (
    <>
      <p>
        udone runs a Vite app's <code>index.html</code> and <code>src</code> as they are: TSX, CSS
        imports, CSS modules, aliases in <code>tsconfig.json</code>, and{" "}
        <code>import.meta.env</code> with the <code>vite-env</code> plugin. Moving one takes a few
        steps, and udone says each one when it is missing.
      </p>

      <h2>1. Run tidy, and turn on the plugins it names</h2>
      <p>
        In the app's directory, run <code>udone tidy</code>. It names every plugin the app needs and
        prints the <code>"udone"</code> field that turns them all on: for React, the{" "}
        <code>commonjs</code> and <code>react</code> plugins. Add <code>react-refresh</code> for what{" "}
        <code>@vitejs/plugin-react</code> did in dev. Put the field in <code>package.json</code> and
        run <code>tidy</code> again: it writes <code>js.lock</code> and{" "}
        <code>js.importmap.json</code>.
      </p>
      <p>
        Vite's own packages, such as <code>vite</code>, <code>@vitejs/plugin-react</code> and{" "}
        <code>vite-plugin-solid</code>, are not fetched: udone does their work. <code>tidy</code>{" "}
        names them, for you to take out of <code>package.json</code> when the app is done with Vite.
      </p>

      <h2>2. Mark where the import map goes</h2>
      <p>
        Add <code>&lt;!-- importmap --&gt;</code> inside <code>&lt;head&gt;</code>, before any module
        script. <code>dev</code> and <code>build</code> put the import map there.
      </p>
      <CodeBlock code={marker} label="index.html" />

      <h2>3. public stays where it is</h2>
      <p>
        As in Vite, <code>dev</code> serves <code>public/vite.svg</code> at <code>/vite.svg</code>,
        and <code>build</code> writes it as <code>dist/vite.svg</code>, unchanged and under its own
        name. With a <code>public</code> directory, nothing else of the app's root goes into{" "}
        <code>dist</code> or to the browser but <code>index.html</code> and <code>src</code>, so the
        tools' files beside them, such as <code>deno.json</code>, <code>README.md</code> or{" "}
        <code>tsconfig.app.json</code>, stay home. Another page, such as <code>about.html</code>, or
        a file the host reads, such as <code>_headers</code>, goes into <code>public</code> to be
        served as it is.
      </p>
      <p>
        <code>index.html</code>'s <code>/vite.svg</code> becomes <code>./vite.svg</code> in{" "}
        <code>dist</code>, so the page finds it under any base path. A URL in your modules or style
        sheets, such as <code>"/vite.svg"</code>, is left as it is, as in Vite: it names the host's
        root, so it holds only when the app is served there. A file in <code>public/src</code>,{" "}
        <code>public/@udone</code> or <code>public/index.html</code> would be served where udone
        serves the app's own, and <code>build</code> stops naming it.
      </p>

      <h2>What stays behind</h2>
      <p>
        <code>vite.config.*</code> is not read, and neither it nor another package manager's
        lockfile goes into the build or to the browser. A Vite plugin with no udone plugin that does
        its work does not move; <a href="/plugins">Plugins</a> lists what udone has, and{" "}
        <a href="/scope">What udone does</a> what it does not do.
      </p>
    </>
  );
}
