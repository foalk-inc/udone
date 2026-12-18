import { For, Show } from "solid-js";
import type { JSX } from "@solidjs/web";

const repo = "https://github.com/udone-dev/udone";

const rules = [
  "Package code does what it was published to do. udone may change where an import points, add a small module of its own, or, in a build, minify, join and shake package files.",
  "No fixes for one particular library: what udone handles follows a web or npm convention any package can use.",
  "A different way of running packages is a plugin you turn on by name.",
  "What udone decides about your packages is written where you can read it: js.importmap.json, and, for build, shaken.json in the output.",
  "Package code never runs with your machine's rights, only in a browser.",
  "What does not fit these rules is an error that says why, not a workaround.",
] as const;

interface Handled {
  readonly name: string;
  readonly body: JSX.Element;
  readonly since?: string;
}

const handled: readonly Handled[] = [
  {
    name: "TypeScript and JSX",
    body: "Compiled for the runtime plugin the app turns on: on request in dev, ahead of time by build.",
  },
  {
    name: "Imports as TypeScript resolves them",
    body: "Without extensions, @/ for src, or from the app root. Only your app's imports are rewritten.",
    since: "0.5.0",
  },
  {
    name: "Style sheets, CSS modules, images",
    body: 'import "./index.css", import styles from "./card.module.css", and import logo from "./logo.svg" work with no plugin.',
    since: "0.5.0",
  },
  {
    name: "Imports of packages",
    body: "An import map points each name at a file of the locked version, with its hash.",
  },
  {
    name: "Imports inside a package without the extension",
    body: "The import map redirects ./util to ./util.js, or a folder to its index.js.",
  },
  {
    name: 'Barrel entries, in packages marked "sideEffects": false',
    body: "The name points at a small module that re-exports just what your app imports.",
  },
  {
    name: "Packages that read process.env",
    body: "The page defines process.env.NODE_ENV, and nothing else of Node.",
  },
  {
    name: "JSR packages",
    body: (
      <>
        Declared as "@scope/name": "jsr:^1.0.0" and fetched from JSR's npm registry. See{" "}
        <a href="/packages">Package management</a>.
      </>
    ),
    since: "0.6.0",
  },
  {
    name: "Local packages",
    body: (
      <>
        A package of your repository, declared as "@acme/client": "file:../packages/client" and imported
        by its name only: its modules are bundled with your app's, and an app sheet's @import of its style
        sheet by name is joined in. Nothing of it is written to the output of its own. See{" "}
        <a href="/packages">Package management</a>.
      </>
    ),
    since: "0.6.0",
  },
  {
    name: "Packages in a build",
    body:
      "Written into the output, minified, apart from the app's code, so the page loads them from its own host. CommonJS files become ES modules, and files only one entry reaches are joined into it.",
  },
  {
    name: "Tree shaking in a build",
    body:
      'For packages that declare "sideEffects", each module keeps only the code the imported names need: an app that only calls z.string() loads 22 kB of zod, not 92. shaken.json in the output says what each module kept and why.',
    since: "0.6.0",
  },
  {
    name: "Plugins",
    body: (
      <>
        CommonJS, React code on Preact, React Fast Refresh, Tailwind CSS and import.meta.env. See{" "}
        <a href="/plugins">Plugins</a>.
      </>
    ),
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
      "udone has no JavaScript runtime on the server. Your server, in any language, serves the built files and its API, and fills in a page's first HTML from its own templates.",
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
        udone serves packages without bundling them. This page lists what it changes on the way to
        the browser, and what it leaves alone on purpose.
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
