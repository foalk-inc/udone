import { For } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import KnownLimits from "./components/KnownLimits.tsx";

const files = [
  {
    name: "package.json",
    body: "dependencies and devDependencies, as npm ranges such as ^2.0.5. You edit it, or tidy does.",
  },
  {
    name: "js.lock",
    body: "The resolved versions and their sha512 integrity.",
  },
  {
    name: "js.importmap.json",
    body: "Where each import points, and a sha384 hash for every package file the app reaches.",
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

const jsrExample = `// package.json
"@qumo/moq": "jsr:^0.31.0"

// src/main.ts
import { connect } from "@qumo/moq";

// js.importmap.json
"@qumo/moq": "@jsr/qumo__moq@0.31.0/src/mod.js"`;

const tidyExample = `// src/main.tsx gains two imports
import { serialize } from "seroval"; // already in js.lock, through Solid
import { nanoid } from "nanoid";     // not in js.lock

// tidy writes to package.json
"seroval": "^1.8.6"  // the locked version, unchanged
"nanoid": "^6.0.2"   // the newest version old enough`;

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
        Packages are served as published. Where one imports <code>./util</code> for{" "}
        <code>./util.js</code>, the import map redirects it. Where an entry only re-exports
        thousands of files, as icon libraries do, and the package is marked{" "}
        <code>"sideEffects": false</code>, its name points at a small module with just the names
        your app imports. When a package still means 100 files or more, <code>tidy</code>,{" "}
        <code>dev</code> and <code>build</code> warn and say why.
      </p>

      <h2>When versions change</h2>
      <ul>
        <li>
          <code>dev</code> and <code>build</code> never rewrite <code>js.lock</code>.
        </li>
        <li>
          <code>tidy</code> keeps locked versions, adds what <code>src</code> imports and drops
          what it no longer does.
        </li>
        <li>
          <code>tidy -u</code> resolves everything again. It is the only way versions go up.
        </li>
        <li>
          Versions published less than <code>-min-age</code> ago (24 hours by default) are
          skipped.
        </li>
      </ul>

      <h2>tidy</h2>
      <p>
        <code>tidy</code> reads every module under <code>src</code> and makes{" "}
        <code>dependencies</code> match what they import, type imports included. A package already
        in <code>js.lock</code> as an indirect dependency keeps its locked version; only a new one
        gets the newest version. <code>devDependencies</code> are left alone.
      </p>
      <CodeBlock code={tidyExample} label="Example" />
      <p data-since="0.5.0">
        Tests are not read: declare a package only they import in <code>devDependencies</code> by
        hand.
      </p>

      <h2 data-since="0.6.0">JSR packages</h2>
      <p data-since="0.6.0">
        Declare a <a href="https://jsr.io">JSR</a> package with <code>jsr:</code> before its range,
        as pnpm and Deno do, and import it by its own name. It comes from JSR's npm registry with
        an integrity like any npm package's. <code>npx jsr add</code>'s form,{" "}
        <code>"npm:@jsr/qumo__moq@^0.31.0"</code>, works too; no other <code>npm:</code> alias
        does. CDNs do not have JSR packages, so when the lock holds one, <code>dev</code> serves
        every package from the cache.
      </p>
      <div data-since="0.6.0">
        <CodeBlock code={jsrExample} label="A JSR package" />
      </div>

      <h2>Importing while dev runs</h2>
      <p>
        A new import from a declared package works at once: <code>dev</code> fetches and verifies
        the files, updates <code>js.importmap.json</code> and reloads the page. A package that{" "}
        <code>package.json</code> does not declare is an error in the page: run <code>tidy</code>{" "}
        and restart <code>dev</code>.
      </p>

      <h2>Verification</h2>
      <p>
        Every package is checked against its sha512 before anything is written, and the browser
        checks each file against its sha384 when it loads it. See{" "}
        <a href="/supply-chain">Supply chain</a> for what this covers.
      </p>

      <KnownLimits>
        <ul>
          <li>
            CommonJS packages need the <code>commonjs</code> plugin (see{" "}
            <a href="/plugins">Plugins</a>).
          </li>
          <li>One version per package name.</li>
          <li>The default npm registry only, without authentication.</li>
          <li data-since="0.6.0">
            A JSR package cannot share its name with an npm package another package depends on.
          </li>
          <li>
            After editing <code>package.json</code>, run <code>tidy</code> and restart{" "}
            <code>dev</code>.
          </li>
        </ul>
      </KnownLimits>
    </>
  );
}
