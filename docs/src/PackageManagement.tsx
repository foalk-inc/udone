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

const gitExample = `// package.json
"github.com/owner/repo": "git:^0.1.0",
"github.com/owner/mono/packages/ui": "git:^0.1.0"

// src/main.ts
import { greet } from "github.com/owner/repo";`;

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

const localExample = `// frontend/package.json, beside packages/client
"dependencies": {
  "@acme/client": "file:../packages/client"
}

// frontend/src/App.tsx
import { session } from "@acme/client";`;

const localSheetExample = `/* packages/design/package.json */
"exports": { ".": "./tokens.ts", "./web.css": "./generated/web.css" }

/* frontend/src/index.css */
@import "@acme/design/web.css";`;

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

      <h2 id="git" data-since="0.6.0">
        Packages from git
      </h2>
      <p data-since="0.6.0">
        Depend on an ESM package straight from a git tag, without publishing to npm, by its
        host/path name and <code>git:</code> before a range or a tag, and import it by that name.{" "}
        <code>tidy</code> fetches it from any HTTPS git host and locks the commit and a hash of its
        files; <code>dev</code> and <code>build</code> compile its TypeScript, and a Solid
        package's JSX with Solid's compiler, as an app's. A package in a monorepo subdirectory is
        tagged with the subdirectory before the version, as in Go: <code>packages/ui/v0.1.0</code>.
        As with npm versions, a tag made less than <code>-min-age</code> ago (24 hours by default)
        is passed over for the one before it, and a pinned one is an error: to take a tag you just
        pushed, run <code>udone tidy -min-age 0</code>.
      </p>
      <div data-since="0.6.0">
        <CodeBlock code={gitExample} label="A package from git" />
      </div>
      <p data-since="0.6.0">
        A private repository needs no setup in udone: it uses the host's <code>machine</code>{" "}
        entry in <code>~/.netrc</code>, then falls back to your <code>git</code>, so its SSH keys
        and credential helpers work. <code>udone check</code> in a package whose{" "}
        <code>package.json</code> declares <code>exports</code> checks it is ready to tag, and
        with <code>-v</code> lists the files a tag would ship.
      </p>

      <h2 data-since="0.6.0">Local packages</h2>
      <p data-since="0.6.0">
        A package that lives beside the app, in the same repository, such as code a web app shares
        with a mobile app, is declared by its directory, as npm, pnpm and Deno read it:
      </p>
      <div data-since="0.6.0">
        <CodeBlock code={localExample} label="package.json" />
      </div>
      <p data-since="0.6.0">
        Its own <code>package.json</code> names its entries in <code>exports</code>{" "}
        (or <code>main</code>), and may declare other local packages the same way. Its files are the
        app's own: <code>dev</code> compiles and serves them below{" "}
        <code>/@udone/local/&lt;name&gt;/</code> and reloads them as you edit them,{" "}
        <code>build</code> bundles them into the app's modules and writes nothing of the package of
        its own, and <code>check</code>{" "}
        checks their types. They are not in <code>js.lock</code> or{" "}
        <code>js.importmap.json</code>, which record what comes from npm.
      </p>
      <p data-since="0.6.0">
        The npm packages a local package imports resolve with the app's, one version of each:{" "}
        <code>tidy</code> adds them to the app's <code>dependencies</code>, within the range the local
        package gives them in <code>dependencies</code> or <code>peerDependencies</code>. So do the
        JSR packages it imports: when it declares one as <code>jsr:</code>, <code>tidy</code>{" "}
        declares it in the app with <code>jsr:</code> too, and the app's declaration is the one that
        counts. A range of a workspace, such as <code>workspace:^</code> or{" "}
        <code>catalog:</code>, means the version the app has. When that version is outside the range
        a local package gives, as after <code>tidy -u</code>, <code>tidy</code> warns.{" "}
        <code>tidy</code> never adds or removes a local package; that is yours to declare, in{" "}
        <code>dependencies</code>, each in a directory of its own, not inside another's. The app
        imports a local package by its name only, never by a path: an import such as{" "}
        <code>../packages/client/mod.ts</code> is an error that names the package (within the app,
        import from <code>src</code> as <code>@/</code>). A local package imports its own files, and
        other packages by their names: an import of any other file is an error, and nothing outside
        the declared directories is served. A{" "}
        <code>node_modules</code> beside a local package, or above the app, is not read: packages come
        from <code>js.lock</code>.
      </p>
      <p data-since="0.6.0">
        A local package's style sheet reaches the page through a sheet of the app, which{" "}
        <code>@import</code>s it by the name the package exports it as:
      </p>
      <div data-since="0.6.0">
        <CodeBlock code={localSheetExample} label="CSS" />
      </div>
      <p data-since="0.6.0">
        <code>dev</code> serves the package's sheet from its directory; <code>build</code> joins it
        into the app's sheet, as it joins the app's own. A module's import of a local package's sheet,
        a CSS module or an asset of a local package (an import of one, <code>new URL()</code>, or a{" "}
        <code>url()</code> in its sheet) is an error for now: keep those files in the app, below{" "}
        <code>src</code>.
      </p>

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
