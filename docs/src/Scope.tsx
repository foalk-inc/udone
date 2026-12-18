import { For, Show } from "solid-js";

const repo = "https://github.com/udone-dev/udone";

const rules = [
  "Package code does what it was published to do. udone may change where an import points, or add a small module of its own beside the files. dev serves them as published, or a strict CommonJS file as an ES module; build writes them minified, and CommonJS files as ES modules.",
  "No fixes for one particular library. What udone handles follows from a web or npm convention that any package can use.",
  "A different way of running packages is a plugin, which you turn on by name.",
  "What udone decides about your packages is written where you can read it: in js.importmap.json, and, for what build alone decides, such as what tree shaking keeps, in the report it writes into the output.",
  "Package code never runs with your machine's rights. udone runs no install scripts and no package code while it resolves, builds or checks; package code runs only in a browser, inside its sandbox.",
  "What does not fit these rules is an error that says why, not a workaround.",
] as const;

interface Handled {
  readonly name: string;
  readonly body: string;
  readonly since?: string;
}

const handled: readonly Handled[] = [
  {
    name: "TypeScript and JSX in your app",
    body: "Compiled for Solid, React or Preact: on request in dev, ahead of time by build.",
  },
  {
    name: "Hono's JSX (hono plugin)",
    body: "Compiled for hono/jsx/dom, like React's and Preact's. The framework is the runtime plugin the app turns on: react, preact, solid or hono.",
    since: "0.5.0",
  },
  { name: "CSS under src", body: "Minified by build." },
  {
    name: "Imports of packages",
    body:
      "An import map in index.html points each name at a file of the locked version, with its hash. build also preloads those files.",
  },
  {
    name: "Imports inside a package that leave out the extension",
    body: "The import map redirects ./util to ./util.js, or a folder to its index.js.",
  },
  {
    name: 'Entries that only re-export, in packages marked "sideEffects": false',
    body: "The package's name points at a small module that re-exports just what your app imports.",
  },
  {
    name: 'Entries that also have code of their own, in packages marked "sideEffects": false',
    body:
      "The same, as long as your app imports only names the entry re-exports from its files and its code leaves alone, as with lucide's icons. build writes the files those names need into that module.",
    since: "0.5.0",
  },
  {
    name: "Packages that read process.env",
    body: "The page defines process.env.NODE_ENV, and nothing else of Node.",
  },
  { name: "@types packages", body: "Never loaded by the page: a browser has no use for types." },
  {
    name:
      'JSR packages, declared as "@scope/name": "jsr:^1.0.0" or "@scope/name": "npm:@jsr/scope__name@^1.0.0"',
    body:
      "Resolved and fetched from JSR's npm registry, npm.jsr.io, where @scope/name is @jsr/scope__name, as JavaScript with its types. Your app imports it by its own name, which js.importmap.json keeps; dev serves its files from the cache, since CDNs do not have them.",
    since: "0.6.0",
  },
  {
    name: "CommonJS packages (commonjs plugin)",
    body: "A loader in the page runs them as published.",
  },
  {
    name: "An ES module of a package that imports a CommonJS file by a relative path (commonjs plugin)",
    body: "As eventemitter3, and so recharts, does: the import map sends the file to a wrapper, as for a CommonJS package.",
    since: "0.5.0",
  },
  {
    name: "Packages in a build",
    body:
      "Written into the output, minified, with their license comments kept in each file before 0.6.0 and from 0.6.0 gathered in udone/licenses.txt instead, so the page loads them from its own host, still apart from the app's code. Each CommonJS file becomes an ES module that runs its code when it is first required, so the page needs no loader, and a file that only passes on another file's exports is left out.",
  },
  {
    name: "CommonJS entries in a build",
    body:
      "The import points straight at the file's module, which runs its code when the page imports it and exports what the wrapper would, so the page makes one request less for each. When another file requires it too, as react-dom requires react, its code runs when the first module that imports it runs, a moment before that require.",
    since: "0.5.0",
  },
  {
    name: "CommonJS files in a build that one entry alone reaches",
    body:
      "Written into that entry's module rather than as files of their own, so react-dom/client is one request, not four. A file that several entries reach, or a file of another package, keeps its own, and each file's code still runs when it is first required.",
    since: "0.5.0",
  },
  {
    name: "ES module files in a build that one entry alone reaches",
    body:
      "Written into that entry's module, as a bundler would, so @solidjs/signals is one request, not 44. A file that several entries of the package import keeps its own, so it still runs once and they share its state; so does a file an import() loads, one that reads import.meta, and the files of an entry in a cycle of imports with another. Another package is still imported through the import map. A module now runs the files it imports from outside it before its own.",
    since: "0.5.0",
  },
  {
    name: 'Tree shaking in a build, for packages that declare their side effects ("sideEffects": false, or a list)',
    body:
      "Each module of the package holds only the code that the names imported from it need, as a bundler leaves it, from what the app's modules and the other packages import: one module per entry still, apart from the app's code. Of a namespace such as zod's z it keeps the members they read, so an app that only calls z.string() loads 22 kB of zod, not 92. A module imported by import(), export * or as a whole object keeps everything, and so does one loaded by its URL, as a worker by new URL(\"./worker.js\", import.meta.url), or that no module imports; so does every module of a package that declares nothing, or that loads its files by a pattern, as import(`./locale/${name}.js`). A name that a module imports and never reads keeps its code. What each module kept, and why one kept everything, is written in shaken.json, beside udone's own files in the output. build reads the app's modules and the packages', not an inline <script type=\"module\"> of index.html, so one that imports such a package fails the build; nor the specifier of an import() of a variable, which may find a name missing.",
    since: "0.6.0",
  },
  {
    name: "React code on Preact (preact-compat plugin)",
    body: "react and react-dom resolve to preact/compat.",
  },
  {
    name: "React Fast Refresh (react-refresh plugin)",
    body: "Components keep their state across edits in dev; react-refresh's runtime loads in the page like any package.",
  },
  {
    name: "Tailwind CSS (tailwind plugin)",
    body: "Tailwind's own executable compiles your style sheets, checked against a recorded hash.",
  },
  {
    name: "Imports as TypeScript resolves them",
    body: "Without extensions, from src through @/, or from the app's root (/src/...), with no plugin and nothing to declare. Only your app's imports are rewritten.",
    since: "0.5.0",
  },
  {
    name: "Imports of style sheets",
    body: 'import "./index.css", or a package\'s import "react-day-picker/style.css", adds the sheet to the page, once however many modules import it. No plugin needed.',
    since: "0.5.0",
  },
  {
    name: "CSS modules",
    body: 'import styles from "./card.module.css" gives the class names, each made the file\'s own; the sheet is added to the page as any other. No plugin needed.',
    since: "0.5.0",
  },
  {
    name: "Imports of images and other files",
    body: 'import logo from "./logo.svg" gives the file\'s URL, written as new URL("./logo.svg", import.meta.url).href. No plugin needed.',
  },
  {
    name: "What goes into a build",
    body: "index.html, what the page refers to (from index.html, the modules and the style sheets), the packages, and the files asked for by a fixed URL beside index.html, such as favicon.ico, robots.txt, _headers and .well-known/. Nothing else; dev serves the same files. There is no public directory: an asset lives beside the module that uses it.",
    since: "0.5.0",
  },
  {
    name: "Tests beside your modules",
    body:
      "Files below src named as a_test.ts, a.test.tsx or a.spec.ts are tests, which another tool runs, such as deno test: dev does not serve them, build leaves them out, and the app may not import them. tidy adds no package for what only they import; check checks their types with the rest.",
    since: "0.5.0",
  },
  {
    name: "import.meta.env (vite-env plugin)",
    body: "The VITE_ variables of .env files and the environment are written into your modules, as Vite does.",
  },
];

interface NotHandled {
  readonly name: string;
  readonly body: string;
  readonly link?: { readonly href: string; readonly label: string };
}

const notHandled: readonly NotHandled[] = [
  {
    name: "Install scripts",
    body:
      "udone never runs code from a package on your machine, so a package that must build itself on install does not work.",
  },
  {
    name: "Third-party build plugins",
    body: "udone runs no third-party plugin code, Vite plugins included.",
  },
  { name: "Node's built-in modules", body: "The app runs in a browser, which has none of them." },
  {
    name: "Server Components and Server Functions",
    body: "They need a bundler that splits the app between server and browser.",
    link: { href: `${repo}/discussions/36`, label: "Why" },
  },
  {
    name: "Server-side rendering",
    body:
      "udone holds no JavaScript runtime on the server. Your server, in any language, serves the built files and its API; a page that needs its first HTML filled in gets it from the server's own templates.",
    link: { href: `${repo}/discussions/248`, label: "ADR 0014" },
  },
  {
    name: "Two versions of one package",
    body: "An error for now.",
    link: { href: `${repo}/issues/23`, label: "Issue" },
  },
];

export default function Scope() {
  return (
    <>
      <p>
        udone serves packages without bundling them. This page lists what it changes on the way to the
        browser, and what it leaves alone on purpose.
      </p>

      <h2>Rules</h2>
      <ol>
        <For each={rules}>{(rule) => <li>{rule}</li>}</For>
      </ol>

      <h2>What udone does</h2>
      <dl class="def-list">
        <For each={handled}>
          {(item) => (
            <>
              <dt data-since={item.since}>{item.name}</dt>
              <dd data-since={item.since}>{item.body}</dd>
            </>
          )}
        </For>
      </dl>

      <h2>What udone does not do</h2>
      <dl class="def-list">
        <For each={notHandled}>
          {(item) => (
            <>
              <dt>{item.name}</dt>
              <dd>
                {item.body}{" "}
                <Show when={item.link}>
                  {(link) => <a href={link().href}>{link().label}</a>}
                </Show>
              </dd>
            </>
          )}
        </For>
      </dl>
    </>
  );
}
