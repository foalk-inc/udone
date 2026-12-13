import { For } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import KnownLimits from "./components/KnownLimits.tsx";

const files = [
  {
    name: "package.json",
    body:
      "Declares dependencies and devDependencies, with npm version ranges such as ^2.0.5. You edit it, or tidy does.",
  },
  {
    name: "js.lock",
    body: "The resolved versions and their sha512 integrity. Commit it.",
  },
  {
    name: "js.importmap.json",
    body:
      "Where each import points, as name@version/path, a sha384 hash for every package file the app reaches, and a hash of the js.lock it was made from. With it, dev needs no package files.",
  },
] as const;

const record = `{
  "lock": "1553546a8d59c98c",
  "imports": {
    "solid-js": "solid-js@2.0.5/dist/solid.dev.js"
  },
  "integrity": {
    "solid-js@2.0.5/dist/solid.dev.js": "sha384-i0FLOyi7…"
  }
}`;

const tidyExample = `// src/main.tsx gains two imports
import { serialize } from "seroval"; // already in js.lock, through Solid
import { nanoid } from "nanoid";     // not in js.lock

// tidy writes to package.json
"seroval": "^1.8.6"  // the locked version, unchanged
"nanoid": "^6.0.2"   // the newest version old enough`;

const localExample = `// frontend/package.json, beside packages/client
"dependencies": {
  "@acme/client": "file:../packages/client"
}

// frontend/src/App.tsx
import { session } from "@acme/client";`;

export default function PackageManagement() {
  return (
    <>
      <p>
        Versions change only when you run a command that says so. Commit all three files below.
      </p>

      <h2>Files</h2>
      <dl class="def-list">
        <For each={files}>
          {(file) => (
            <>
              <dt>
                <code>{file.name}</code>
              </dt>
              <dd>{file.body}</dd>
            </>
          )}
        </For>
      </dl>
      <CodeBlock code={record} label="Part of js.importmap.json" />
      <p>
        Packages written for bundlers sometimes import <code>./util</code> where the file is{" "}
        <code>./util.js</code>, or a folder for its <code>index.js</code>. A browser loads such a
        URL as written, so the record lists these under <code>redirects</code>, and the import map
        sends each to the real file. The packages stay as published, and the hash is the real
        file's.
      </p>
      <p>
        Some packages, such as icon libraries, have an entry that only re-exports thousands of
        files. A browser would load every one before the page could run. When such a package is
        marked <code>"sideEffects": false</code>, the import map points its name at a small module
        that re-exports just the names your app imports. The record lists these under{" "}
        <code>barrels</code>, and <code>dev</code> remakes it when you import a new name. The
        package loads as published instead if you import it whole (<code>import * as</code> or{" "}
        <code>import()</code>), or if another package imports it too. When that means 100 files or
        more, <code>tidy</code>, <code>dev</code> and <code>build</code> warn and say what caused it.
        {" "}
        <code>dev</code> says it in the browser console too.
      </p>

      <h2>When versions change</h2>
      <ul>
        <li>
          <code>dev</code> and <code>build</code> never rewrite <code>js.lock</code>.
        </li>
        <li>
          <code>tidy</code> keeps locked versions, adds what <code>src</code>{" "}
          imports and drops what it no longer does.
        </li>
        <li>
          <code>tidy -u</code> resolves everything again. It is the only way versions go up.
        </li>
        <li>
          Versions published less than <code>-min-age</code>{" "}
          ago (24 hours by default) are skipped when choosing.
        </li>
      </ul>

      <h2>tidy</h2>
      <p>
        <code>tidy</code> reads every module under <code>src</code>, not only those{" "}
        <code>main.tsx</code> reaches, and makes <code>dependencies</code>{" "}
        match what they import. A package that <code>js.lock</code>{" "}
        already holds as an indirect dependency is declared at its locked version, so nothing moves.
        Only a package that is nowhere yet gets a new version. Packages no longer imported are
        removed; a package named only in a type import counts as used.
      </p>
      <CodeBlock code={tidyExample} label="Example" />

      <h2 data-since="0.5.0">Local packages</h2>
      <p data-since="0.5.0">
        A package that lives beside the app, in the same repository, such as code a web app shares
        with a mobile app, is declared by its directory, as npm, pnpm and Deno read it:
      </p>
      <div data-since="0.5.0">
        <CodeBlock code={localExample} label="package.json" />
      </div>
      <p data-since="0.5.0">
        Its own <code>package.json</code> names its entries in <code>exports</code>{" "}
        (or <code>main</code>), and may declare other local packages the same way. Its files are the
        app's own: <code>dev</code> compiles and serves them below{" "}
        <code>/@udone/local/&lt;name&gt;/</code> and reloads them as you edit them,{" "}
        <code>build</code> bundles them into the app's modules, and <code>check</code>{" "}
        checks their types. They are not in <code>js.lock</code> or{" "}
        <code>js.importmap.json</code>, which record what comes from npm.
      </p>
      <p data-since="0.5.0">
        The npm packages a local package imports resolve with the app's, one version of each:{" "}
        <code>tidy</code> adds them to the app's <code>dependencies</code>, within the range the local
        package gives them in <code>dependencies</code> or <code>peerDependencies</code>.{" "}
        <code>tidy</code> never adds or removes a local package; that is yours to declare. A local
        package imports its own files, and other packages by their names: an import of any other file
        is an error, and nothing outside the declared directories is served. Its modules are served;
        its style sheets and assets are not yet.
      </p>

      <h2>Importing while dev runs</h2>
      <p>
        When the app imports something that <code>js.importmap.json</code>{" "}
        does not cover from a declared package, <code>dev</code>{" "}
        fetches the locked packages (into the cache, or a temporary directory it removes
        afterwards), verifies them, updates the file and reloads the page. <code>js.lock</code>{" "}
        stays as it is.
      </p>
      <p>
        Importing a package that <code>package.json</code>{" "}
        does not declare shows an error in the page. Run <code>tidy</code> and restart{" "}
        <code>dev</code>.
      </p>

      <h2>Verification</h2>
      <p>
        Every fetched package is checked against its sha512 integrity before anything is written.
        The per-file sha384 hashes come from those verified packages, and the browser checks each
        file against them when it loads it, from the cache or from the CDN.
      </p>
      <p>
        <code>build</code>{" "}
        checks each package file against its hash before it minifies it, and gives the file it writes
        a hash of its own, which the browser checks.
      </p>

      <KnownLimits>
        <ul>
          <li>
            CommonJS packages need the <code>commonjs</code> plugin (see{" "}
            <a href="/plugins">Plugins</a>); without it they are an error that names them.
          </li>
          <li>One version per package name.</li>
          <li>The default npm registry only, without authentication.</li>
          <li>
            After a change to <code>package.json</code>, run <code>tidy</code> and restart{" "}
            <code>dev</code>.
          </li>
        </ul>
      </KnownLimits>
    </>
  );
}
