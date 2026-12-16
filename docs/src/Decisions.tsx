import { For } from "solid-js";

const discussions = "https://github.com/foalk-inc/udone/discussions";

const records = [
  {
    number: 1,
    discussion: 1,
    title: "Solid 2.0 and the official compiler as WASM",
    body: "The official Solid 2.0 compiler, written in Rust, is built for wasm32-wasip1 and runs inside udone. esbuild strips types. The aim is that users need only the udone binary, and Rust only for developing udone.",
  },
  {
    number: 2,
    discussion: 2,
    title: "package.json and js.lock",
    body: "Dependencies are declared in package.json, resolved with deno_npm and locked in js.lock. The cache only makes things faster. dev and build never rewrite js.lock.",
  },
  {
    number: 3,
    discussion: 3,
    title: "Unbundled delivery through an import map",
    body: "Packages are not bundled. They come from the local cache when it has them and otherwise from a CDN, and the browser verifies every file with the import map's integrity entries.",
  },
  {
    number: 4,
    discussion: 4,
    title: "HMR over WebSocket",
    body: "Edits apply without a reload, and components you did not edit keep their state. CSS swaps in place, and syntax errors show in the page until fixed.",
  },
  {
    number: 5,
    discussion: 5,
    title: "Scope of the first release",
    body: "Develop a small Solid 2.0 app with the dev server, from a single binary on a machine without Node.js. Tailwind, CommonJS and SSR were out of scope, and type checking too, until ADR 0011.",
  },
  {
    number: 6,
    discussion: 14,
    title: "A pure core, with departures in built-in plugins",
    body: "udone serves packages as they are published. What departs from that, such as running CommonJS or swapping React for Preact, is a plugin built into udone and turned on by name in package.json. No third-party plugin code runs.",
  },
  {
    number: 7,
    discussion: 36,
    title: "What React does at run time, not what it leaves to a bundler",
    body: "Every React feature that runs in the browser works, because it is React itself. Server Components and Server Functions need a bundler to split the app, so udone does not support them. The React Compiler is deferred.",
  },
  {
    number: 8,
    discussion: 42,
    title: "One udone binary: commands, versions, releases and install",
    body: "A single udone binary with the compiler embedded, SemVer, releases to dl.udone.dev with SHA256SUMS and build attestations, a one-line installer, and tidy as the one command that brings package.json, the lock and the record in line with the code.",
  },
  {
    number: 9,
    discussion: 99,
    title: "build bundles the app's own modules",
    body: "Amends ADR 0003: build bundles the app's own modules into one file per page. Packages are still not bundled. dev is unchanged.",
  },
  {
    number: 10,
    discussion: 142,
    title: "build serves the packages from its own output",
    body: "build writes the package files into its output, minified after their hashes are checked, with CommonJS as ES modules, so a built page loads nothing from a third party. Each entry of a package is one file of its own, never joined with the app or another package, and loads through the import map.",
  },
  {
    number: 11,
    discussion: 169,
    title: "Types from TypeScript 7, in udonels",
    body: "udone check prints the type errors, and dev prints those of now in the terminal. udonels, a second binary that udone downloads from its own release, holds TypeScript 7's compiler and serves the editor too. Nothing is written into the app: the compiler sees the packages in the cache and udone's options in memory.",
  },
  {
    number: 12,
    discussion: 170,
    title: "The framework is a runtime plugin",
    body: "react, preact, solid or hono in udone.plugins says what the app's JSX compiles for, one at most. The udone field decides how udone behaves; the imports decide the packages; dependencies and js.lock only record them.",
  },
  {
    number: 13,
    discussion: 247,
    title: "Conventions taken on their merits; @/ is src/, no other aliases, no public/",
    body: "udone takes up a convention when it is the only way, or a good way on its own, not because Vite does it. Imports are relative, from src through @/, which needs nothing declared, or from the app's root (/src/...); no other aliases, and no tsconfig.json read. Assets live beside what uses them or in a package that exports them; fixed-URL files sit beside index.html.",
  },
  {
    number: 14,
    discussion: 248,
    title: "No JavaScript runtime for SSR; the server is plain HTTP",
    body: "udone renders nothing on a server. Your server, in any language, serves the built files and JSON, and each side declares its own types. In dev, udone forwards path prefixes to your backend.",
  },
  {
    number: 15,
    discussion: 249,
    title: "Dependencies are source:range; sources are declared",
    body: "npm without a prefix, jsr: and file:, keyed by the package's own name. udone never guesses a registry. Code shared between apps is a local package, imported by its name.",
  },
  {
    number: 16,
    discussion: 304,
    title: "No @ in the paths build writes",
    body: "udone's files go below udone/, and a package below udone/npm/<hash>/ as name/version/, so a built page means the same on every host, whatever it does with @. A package's own file keeps its name, and the page asks for it as the package does. dev keeps /@udone/, which no host serves.",
  },
] as const;

export default function Decisions() {
  return (
    <>
      <p>
        Specifications are recorded as ADRs in{" "}
        <a href={discussions}>GitHub Discussions</a>, one topic each. All are currently
        proposed, and each lists its prototype results and open questions.
      </p>
      <ol class="adr-list">
        <For each={records}>
          {(record) => (
            <li class="card">
              <h2 class="card-title">
                <a href={`${discussions}/${record.discussion}`}>
                  ADR {String(record.number).padStart(4, "0")}: {record.title}
                </a>
              </h2>
              <p>{record.body}</p>
            </li>
          )}
        </For>
      </ol>
    </>
  );
}
