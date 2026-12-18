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
      <p data-since="0.5.0">
        An entry with code of its own gets that module too, as lucide's does beside its 2,000 icons,
        as long as your app imports only names the entry re-exports from its files: what the entry
        defines itself, such as lucide's <code>createIcons</code>, loads the package as published,
        and so does a name the entry's code uses, such as by <code>Menu.Item = MenuItem</code>.
        When that means 100 files or more, <code>tidy</code>, <code>dev</code> and{" "}
        <code>build</code> warn, naming the file that imports it, the name, and what the package's
        files weigh.{" "}
        <code>build</code> writes the files the names you import need into that module, so the page
        makes one request for them.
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
      <p data-since="0.5.0">
        Tests below <code>src</code>, named as <code>a_test.ts</code>, <code>a.test.tsx</code> or{" "}
        <code>a.spec.ts</code>, are not read for what to add: declare a package only they import in{" "}
        <code>devDependencies</code> by hand, if <code>check</code> is to find its types. A dependency
        they still mention is not removed.
      </p>
      <CodeBlock code={tidyExample} label="Example" />

      <h2 data-since="0.6.0">JSR packages</h2>
      <p data-since="0.6.0">
        A package published to <a href="https://jsr.io">JSR</a> is declared with <code>jsr:</code>{" "}
        before its range, the way pnpm and Deno write it, and imported by its own name. It comes
        from JSR's npm registry, <code>npm.jsr.io</code>, which publishes{" "}
        <code>@scope/name</code> as <code>@jsr/scope__name</code>, built to JavaScript with its
        types, with an integrity like any npm package's. A JSR package that depends on another
        imports it by that <code>@jsr/</code> name, and on npm packages as usual.
      </p>
      <CodeBlock code={jsrExample} label="A JSR package" />
      <p data-since="0.6.0">
        <code>npx jsr add</code>, JSR's instructions for npm, writes the same package as npm's
        alias, <code>"@qumo/moq": "npm:@jsr/qumo__moq@^0.31.0"</code>, and udone reads that too, under
        the package's own name; <code>tidy</code> keeps it as written. Any other <code>npm:</code>
        {" "}
        alias is an error: udone has none.
      </p>
      <p data-since="0.6.0">
        <code>js.lock</code> records the tarball of each JSR package, so it says where the package
        came from, and takes back no tarball from anywhere else. <code>-min-age</code> and{" "}
        <code>-offline</code> work as for npm. CDNs such as jsDelivr do not have JSR's packages, so
        when the lock holds one, <code>dev</code> serves every package from the cache;{" "}
        <code>build</code> hosts them as it hosts all packages. <code>tidy</code>{" "}
        never adds a JSR package by itself: a name the npm registry does not have is an error that
        says how to declare it.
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
        a hash of its own, which the browser checks. <a href="/supply-chain">Supply chain</a>{" "}
        says what this covers, and what it does not.
      </p>

      <KnownLimits>
        <ul>
          <li>
            CommonJS packages need the <code>commonjs</code> plugin (see{" "}
            <a href="/plugins">Plugins</a>); without it they are an error that names them.
          </li>
          <li>One version per package name.</li>
          <li>The default npm registry only, without authentication.</li>
          <li data-since="0.6.0">
            JSR packages only as <code>"@scope/name": "jsr:range"</code> or{" "}
            <code>"@scope/name": "npm:@jsr/scope__name@range"</code>, under their own name, and only
            when no package depends on an npm package of that name: the page has one import of a name
            for all its modules. No other <code>npm:</code> aliases.
          </li>
          <li>
            After a change to <code>package.json</code>, run <code>tidy</code> and restart{" "}
            <code>dev</code>.
          </li>
        </ul>
      </KnownLimits>
    </>
  );
}
