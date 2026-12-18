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
        imports, CSS modules, and{" "}
        <code>import.meta.env</code> with the <code>vite-env</code> plugin. Moving one takes a few
        steps, and udone says each one when it is missing.
      </p>
      <p data-since="0.6.0">
        A Solid app must be on Solid 2 first, with <code>solid-js</code> 2 and{" "}
        <code>@solidjs/web</code>: udone compiles Solid with Solid's own 2.0 compiler, whose code
        needs Solid 2's runtime, and Solid 1 has no compiler that runs without Node. With{" "}
        <code>solid-js</code> 1 declared, <code>tidy</code>, <code>dev</code> and{" "}
        <code>build</code> stop and say so. React and Preact apps move as they are.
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
      <p>
        <code>@/</code> is <code>src/</code>, as shadcn/ui writes it, with nothing to declare:{" "}
        <code>@/lib/utils</code> works as it is. udone reads no other alias; <code>tidy</code>{" "}
        names each import through one, such as <code>~/lib/utils</code>, to write as{" "}
        <code>@/lib/utils</code>. udone reads no <code>tsconfig.json</code>, so its{" "}
        <code>paths</code> change nothing; keep the file for other tools if you like.
      </p>

      <h2>2. Mark where the import map goes</h2>
      <p>
        Add <code>&lt;!-- importmap --&gt;</code> inside <code>&lt;head&gt;</code>, before any module
        script. <code>dev</code> and <code>build</code> put the import map there.
      </p>
      <CodeBlock code={marker} label="index.html" />

      <h2>3. Move what is in public</h2>
      <p>
        udone has no <code>public</code> directory. Move an image beside the module that uses it
        and import it, or into a folder named for what it holds, such as <code>src/brand/</code>,
        that exports it: <code>new URL("./logo.svg", import.meta.url).href</code>. Files asked for
        by a fixed URL, such as <code>favicon.ico</code> and <code>robots.txt</code>, go beside{" "}
        <code>index.html</code>.
      </p>

      <h2 data-since="0.6.0">With a coding agent</h2>
      <p data-since="0.6.0">
        <code>vite.config.*</code> and <code>deno.json</code> say more than these steps cover: a
        proxy, <code>define</code>, aliases, plugins of the app's own. The{" "}
        <a href="https://github.com/udone-dev/udone/tree/main/skills/move-to-udone">
          move-to-udone
        </a>{" "}
        skill tells an agent such as Claude Code how each moves, and what to report rather than work
        around. Put it in the app's <code>.claude/skills/</code> and ask the agent to move the app.
      </p>

      <h2>What stays behind</h2>
      <p>
        <code>vite.config.*</code> is not read, and neither it nor another package manager's
        lockfile goes into the build or to the browser. A <code>server.proxy</code> moves to{" "}
        <code>udone.proxy</code> in <code>package.json</code>, in the same form: see{" "}
        <a href="/dev-server">Dev server</a>. A Vite plugin with no udone plugin that does
        its work does not move; <a href="/plugins">Plugins</a> lists what udone has, and{" "}
        <a href="/scope">What udone does</a> what it does not do.
      </p>
      <p data-since="0.6.0">
        Decorators compile as standard (TC39) ones; <code>experimentalDecorators</code> is ignored,
        with a warning. In Lit, write <code>@property() accessor count = 0</code>.
      </p>
    </>
  );
}
