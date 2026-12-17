import CodeBlock from "./components/CodeBlock.tsx";
import KnownLimits from "./components/KnownLimits.tsx";

const urls = `cached:     /@udone/npm/solid-js@2.0.5/dist/solid.dev.js
not cached: https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.dev.js`;

const hot = `if (import.meta.hot) {
  import.meta.hot.data;        // kept across updates
  import.meta.hot.accept();    // apply updates in place
  import.meta.hot.dispose(fn); // clean up before the next version
  import.meta.hot.invalidate(); // fall back to a full reload
}`;

const proxyConfig = `{
  "udone": {
    "proxy": {
      "/api": "http://127.0.0.1:8080",
      "/ws": "$DEV_WS_BASE"
    }
  }
}`;

export default function DevServer() {
  return (
    <>
      <h2>Serving</h2>
      <ul>
        <li>
          <code>index.html</code> is served with the import map inserted at{" "}
          <code>&lt;!-- importmap --&gt;</code>, followed by the HMR client.
        </li>
        <li>
          <code>.tsx</code>, <code>.ts</code> and <code>.jsx</code> modules under <code>src</code>{" "}
          are compiled on request, each import rewritten to the file it means (see{" "}
          <a href="/getting-started">Imports</a>). A plain <code>.js</code> and the other files
          under <code>src</code> are served as they are.
        </li>
        <li data-since="0.5.0">
          The other files beside <code>index.html</code>, such as <code>/favicon.svg</code>, are
          served as they are, except dotfiles and dot folders (<code>.env</code>,{" "}
          <code>.git</code>), <code>package.json</code>, the lock files,{" "}
          <code>js.importmap.json</code>, <code>vite.config.*</code>, and what is in{" "}
          <code>node_modules</code> and <code>dist</code>.
        </li>
        <li data-since="0.5.0">
          A file that is not a module is served only if <code>build</code> writes it: if the page
          refers to it, from <code>index.html</code>, a module dev served or a style sheet, or if it
          is asked for by a fixed URL, as <code>favicon.ico</code> and <code>robots.txt</code> are.
          The rest is a 404 that says why, so that what works in dev works built. When dev restarts,
          the page reloads.
        </li>
        <li>Nothing is bundled. The browser loads each module as its own file.</li>
      </ul>

      <h2>Packages: cache or CDN</h2>
      <p>
        With <code>-cache</code> holding the locked packages, they are served locally; otherwise
        the browser loads them from the CDN. Either way, each file is checked against its hash.
      </p>
      <CodeBlock code={urls} label="Package URLs" />

      <h2 data-since="0.5.0">Proxy to a backend</h2>
      <p data-since="0.5.0">
        <code>udone.proxy</code> in <code>package.json</code> sends the requests whose path starts
        with a prefix to a backend, as Vite's <code>server.proxy</code> does, so the app fetches{" "}
        <code>/api/users</code> on its own origin and the backend needs no CORS in development.
      </p>
      <div data-since="0.5.0">
        <CodeBlock code={proxyConfig} label="package.json" />
      </div>
      <ul data-since="0.5.0">
        <li>
          The path and query are kept: <code>/api/users?page=2</code> goes to{" "}
          <code>http://127.0.0.1:8080/api/users?page=2</code>. The longest prefix wins, and a prefix
          matches as text, so <code>/api</code> takes <code>/apix</code> too.
        </li>
        <li>
          Any method goes, and WebSocket upgrades pass through. The backend gets its own{" "}
          <code>Host</code>, as with Vite's <code>changeOrigin</code>, and the page's in{" "}
          <code>X-Forwarded-Host</code>.
        </li>
        <li>
          A target is an origin, <code>http</code> or <code>https</code>, with no path. One written
          {" "}
          <code>"$NAME"</code> is that environment variable, so one checkout can point at different
          backends; while it is unset or empty, its prefix is not proxied.
        </li>
        <li>
          A target may also be written as Vite writes it,{" "}
          <code>{'{"target": "http://127.0.0.1:8080", "changeOrigin": true}'}</code>, with{" "}
          <code>ws</code>, which udone always does, true if at all. Any other of Vite's options, such
          as <code>rewrite</code>, is an error that names it: the backend gets the path as the page
          asked for it.
        </li>
        <li data-since="0.5.1">
          With <code>"changeOrigin": false</code>, the backend gets the page's{" "}
          <code>Host</code> instead, as behind a reverse proxy that keeps it, such as a CDN in front
          of your server. Use it when the backend decides by <code>Host</code>, as when it checks
          that a return URL after login is its own.
        </li>
        <li>
          A prefix may not take <code>/src/</code> or <code>/@udone/</code>, which dev serves itself.
          When the backend does not answer, the request gets a 502 that says so.
        </li>
        <li>
          Only <code>dev</code> proxies; <code>build</code> ignores it.
        </li>
      </ul>

      <h2>HMR</h2>
      <p>
        Solid's refresh transform from the official compiler keeps the state of components you
        did not edit. The component you edited runs again, so its own signals start from their
        initial values. Preact has no refresh transform yet, so an edit to its components reloads
        the page, as it does for React by default.
      </p>
      <p>
        With the <a href="/plugins">react-refresh plugin</a>, an edit to a React component keeps
        the state of the components on the page, as React Fast Refresh does with Vite.
      </p>
      <ul>
        <li>A changed module that accepts updates is imported again in place.</li>
        <li>A changed style sheet is swapped without a reload.</li>
        <li>
          When a change cannot be applied in place, or the import map changed, the page reloads.
        </li>
        <li>A module that does not compile shows its error over the page until it is fixed.</li>
      </ul>
      <p>
        Modules can use <code>import.meta.hot</code>, the part of the API that{" "}
        <code>solid-js/refresh</code> needs:
      </p>
      <CodeBlock code={hot} label="import.meta.hot" />

      <KnownLimits>
        <ul>
          <li>
            Only <code>.tsx</code>, <code>.ts</code>, <code>.jsx</code>, <code>.js</code>,{" "}
            <code>.mjs</code> and <code>.css</code> under <code>src</code>, and{" "}
            <code>index.html</code>, are watched: through the system's file notifications, and by
            polling where they do not arrive. Only components are swapped in place; an edit to
            other modules reloads the page.
          </li>
          <li>The page does not reconnect after the server stops.</li>
        </ul>
      </KnownLimits>
    </>
  );
}
