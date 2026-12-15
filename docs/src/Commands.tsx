import { For } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";

const usage = `udone new [flags] DIR
udone dev [flags] [DIR]
udone build [flags] [DIR]
udone check [flags] [DIR]
udone env [flags] [DIR]
udone tidy [flags] [DIR]
udone version`;

interface Command {
  readonly name: string;
  readonly body: string;
  readonly since?: string;
}

const commands: readonly Command[] = [
  {
    name: "new DIR",
    body:
      "Writes an app from the template -template names into DIR, which must be missing or empty, then runs tidy on it: the packages its files import are declared at their newest versions, locked and recorded.",
  },
  {
    name: "dev",
    body:
      "Starts the dev server. Needs js.lock and never rewrites it; fails when js.lock is missing or disagrees with package.json. Keeps js.importmap.json covering what the app imports.",
  },
  {
    name: "tidy",
    body:
      "Makes dependencies in package.json match what src imports, then locks and records them: fetches and verifies the packages, then writes js.lock and js.importmap.json. A package js.lock already holds keeps its version; a new one gets the newest version old enough. With -u, every package is resolved again, to the newest version package.json allows: the only way versions you already have go up. devDependencies are left alone. Run it after changing package.json by hand.",
  },
  {
    name: "check",
    body:
      "Reports the app's type errors, one a line as path:line:col: message, and exits with 1 when there are any, like go vet. It runs udonels, which holds TypeScript 7's compiler, so that udone stays small for whoever never checks a type: udone downloads udonels from its own release the first time, checked against the release's SHA256SUMS, and puts it beside itself, or in the cache where it cannot write there; it uses one named in UDONELS instead. The app needs no tsconfig.json and no node_modules, and check writes nothing into it: TypeScript finds the packages' types in the cache, and takes how JSX compiles, the aliases and preact-compat from what dev and build use. Needs js.lock, as dev does. With -baseline widely (or newly, or a year such as 2024), check also reports each use of a web feature beyond that Baseline, such as document.startViewTransition, with the first version of each browser that supports it, and exits with 1 for those too; with -browsers it prints the earliest version of each browser that supports every feature the app uses, and the use that needs it. That counts what the app needs though its source does not use it: import maps, which every page of udone loads its modules through, and, with the tailwind plugin, what Tailwind's output uses (Chrome 111, Safari 16.4 and Firefox 128). Those count for -browsers only, not against -baseline. Only what TypeScript's own declarations declare counts: the DOM, the other web APIs and JavaScript's built-ins, not packages. The styles count too, in the style sheets under src, in index.html's <style> elements and style attributes, and in JSX's style, whether a string or an object such as style={{containerType: \"inline-size\"}}: their properties and the keywords of their values, at-rules, their media features and those features' values such as (color-gamut: p3), pseudo-classes and pseudo-elements, functions such as color-mix(), units such as dvh and cqi, media queries' range syntax such as (width >= 40rem), and nesting; not what only a context names, or a package's style sheets. index.html counts too, and so does the HTML of JSX, such as <dialog> in a component: their elements such as <dialog>, their attributes such as loading on <img> and the global popover, and those attributes' values such as <input type=\"date\"> and hidden=\"until-found\", in JSX when they are strings; not the hints of <meta name>, <meta http-equiv> and <link rel>, such as <meta name=\"theme-color\">, which a browser that does not know them ignores. Nor does CSS that only finishes how the page looks or feels, which a browser without it skips: cursor, text-wrap: pretty, balance and stable, text-wrap-style, scrollbar-color, scrollbar-width, accent-color, caret-color, caret-shape, hyphens, hyphenate-character, text-rendering, text-underline-offset, text-decoration-thickness and scroll-behavior; the editor's hover still shows them. In a sheet the tailwind plugin compiles, Tailwind's own at-rules, such as @apply, do not count; what Tailwind's output needs is not counted. The data is web-features (what caniuse.com and MDN show as Baseline), fetched into the cache once, at a version udone pins.",
    since: "0.5.0",
  },
  {
    name: "env",
    body:
      "Prints the app as udonels takes it, as JSON: where its packages are in the cache, the package that gives its JSX its types, and its plugins. It fetches the packages first. udonels asks for it when it runs by itself; udone check and dev hand it over. -web-features fetches web-features too.",
    since: "0.5.0",
  },
  {
    name: "upgrade",
    body:
      "Replaces udone itself with the latest release, or the one UDONE_VERSION names. The download is checked against the release's SHA256SUMS, and it prints the command that verifies where the binary was built. tidy -u is for your app's packages.",
  },
  {
    name: "version",
    body: "Prints the version and the date it was released.",
  },
  {
    name: "build",
    body:
      "Writes the app as static files for any host and base path. TSX, TS and JSX under src are compiled to .js; from 0.4.0 the app's own modules are bundled into one file per page. Packages stay imports of that file, so they run before any of the app's modules, and a package only an import() needs loads with the page. The other files are copied, except package.json, js.lock, js.importmap.json, dist and dotfiles. An -out inside the app, such as the default, is emptied first; one outside it is written over. The output is for production: no dev checks and no hot module code, with the compiled TSX and the CSS under src minified. index.html declares the modules the page always loads with modulepreload, so the browser need not find them one import at a time: the packages' with their hashes. Packages load through the recorded import map, using their production files, and are never bundled: one file per package file. Before 0.4.0 they load from the CDN as published. From 0.4.0 build writes them into the output below @udone/npm/, minified with their license comments kept, so the page loads them from its own host and nothing from a third party: each file must match its recorded hash before it is minified, and the page checks it against the hash of the file as written. With the commonjs plugin, build also makes each CommonJS file an ES module, so the page needs no loader, and leaves out the files that only pass on another file's exports once NODE_ENV is production, such as react/index.js. build fetches the package files into the cache if they are not there yet. Reads js.lock and js.importmap.json and fails if they are out of date; never rewrites them.",
  },
];

const flags = [
  {
    name: "-u",
    value: "",
    body: "tidy only: resolve every package again, ignoring the versions in js.lock.",
  },
  {
    name: "-cache",
    value: "dir",
    body:
      "The cache directory, global and outside the app. Default: udone in your user cache directory, or UDONE_CACHE. It only makes things faster: when it holds the locked packages, dev serves them locally. From 0.4.0 build reads the packages from it, fetching them first if needed, and keeps them there minified, so that the next build of the same packages does not minify them again.",
  },
  {
    name: "-cdn",
    value: "url",
    body:
      "Where the browser loads packages that are not cached in dev. Before 0.4.0, also where it loads every package after build; from 0.4.0 it is a dev flag only. Default: https://cdn.jsdelivr.net/npm/.",
  },
  {
    name: "-addr",
    value: "host:port",
    body: "dev only: where it listens. Default: 127.0.0.1:5199.",
  },
  {
    name: "-check",
    value: "=false",
    body:
      "dev only: check no types. Otherwise dev checks them as udone check does, when it starts and after each change, without making the page wait, and prints the type errors now whenever they change: up to 10, then how many more. The block printed last is the app's errors now. It prints the browsers that run the app too, as udone check -browsers counts them, whenever they change, as a line such as Runs in Chrome 123, Edge 123, Firefox 120, Safari 17.5.",
    since: "0.5.0",
  },
  { name: "-out", value: "dir", body: "build only: where it writes. Default: DIR/dist." },
  {
    name: "-browsers",
    value: "",
    body: "check only: also print the earliest version of each browser that supports every web feature the app uses.",
  },
  {
    name: "-baseline",
    value: "widely",
    body: "check only: also report each use of a web feature beyond this Baseline, widely, newly or a year such as 2024, and exit with 1 for it as for a type error. A flag, not a setting: CI passes it where the app's browsers must hold; without it, nothing fails, and dev and the editor only show where each feature runs.",
    since: "0.5.0",
  },
  {
    name: "-template",
    value: "name",
    body: "new only: the app it writes, react, preact or solid. Default: react.",
  },
  {
    name: "-min-age",
    value: "duration",
    body:
      "Skip versions published more recently than this when choosing versions. Default: 24h. 0 turns it off.",
  },
  {
    name: "-wasm",
    value: "path",
    body:
      "A udone-solid.wasm to use in place of the one built in, or UDONE_WASM. For developing udone.",
  },
  { name: "-v", value: "", body: "Also log every request and fetched package." },
  {
    name: "-offline",
    value: "",
    body:
      "Make no request: use only what the cache holds, and fail naming the first thing it lacks. tidy works while js.lock already holds every package the app imports; dev serves every package from the cache, never from -cdn; build still writes the CDN's URLs, as offline is about this machine, not the site. Run the command once online first, so that the cache holds what it needs; check also needs the packages of types, which only check fetches.",
    since: "0.5.0",
  },
] as const;

export default function Commands() {
  return (
    <>
      <CodeBlock code={usage} label="Usage" />
      <CodeBlock code="udone upgrade" label="Usage of upgrade" />
      <p>
        DIR is the app, the current directory by default. Flags come after the command and before
        DIR, as in <code>udone dev -addr :3000 my-app</code>.
      </p>

      <h2>Commands</h2>
      <dl class="def-list">
        <For each={commands}>
          {(command) => (
            <>
              <dt data-since={command.since}>
                <code>{command.name}</code>
              </dt>
              <dd data-since={command.since}>{command.body}</dd>
            </>
          )}
        </For>
      </dl>

      <h2>Flags</h2>
      <dl class="def-list">
        <For each={flags}>
          {(flag) => (
            <>
              <dt data-since={"since" in flag ? flag.since : undefined}>
                <code>
                  {flag.name} {flag.value}
                </code>
              </dt>
              <dd data-since={"since" in flag ? flag.since : undefined}>{flag.body}</dd>
            </>
          )}
        </For>
      </dl>

      <div>
        <h2>Hashed file names</h2>
        <p>
          <code>build</code> names the files it bundles the app into by their content, as{" "}
          <code>src/main.1a2b3c4d.js</code>. With several entry scripts, that is{" "}
          <code>udone/app.1a2b3c4d.js</code> and a small file per entry that imports it. udone's
          own modules below <code>udone</code> (<code>@udone</code> before 0.5.0), such as the barrels' wrappers, are named
          the same way, and each style sheet under <code>src</code> is also written as{" "}
          <code>src/style.1a2b3c4d.css</code>. index.html points at these names. A host can keep
          these files for good: serve names matching <code>{".[0-9a-f]{8}.js"}</code> and{" "}
          <code>{".[0-9a-f]{8}.css"}</code> with{" "}
          <code>Cache-Control: public, max-age=31536000, immutable</code>, and keep revalidating
          index.html. The packages are below a directory named by the content of all of them, as{" "}
          <code>udone/npm/1a2b3c4d/</code>, each package as <code>react/19.2.0/</code>, with no{" "}
          <code>@</code>, which some hosts redirect; serve everything below such a directory the same way.
          A returning visitor then asks the host for index.html alone. The other files
          keep their names, since something may name them by URL: the style sheets under their own
          names too, the plain <code>.js</code> files copied from <code>src</code>, and the rest.
        </p>
        <p data-since="0.5.0">
          A style sheet under <code>src</code> is written with the sheets it <code>@import</code>s
          joined into it, in their order, as Vite does: your own, as{" "}
          <code>@import "./theme.css"</code>, and a package's, as{" "}
          <code>@import "@fontsource/inter/700.css"</code>. The page then loads its style in one
          request, where the browser would find each <code>@import</code> only once the sheet
          before it had arrived. An <code>@import</code> with conditions, as{" "}
          <code>layer(base)</code> or <code>print</code>, keeps them around what it joined, and
          each <code>url()</code> still names the font or image it named. A package's sheet is joined
          only if it matches the hash <code>js.importmap.json</code> records, and keeps its license
          comments. Sheets that Tailwind compiles, and CSS modules, are not joined. CSS lets an{" "}
          <code>@import</code> come only before the rules, so a join moves the ones it leaves, as a
          URL, to the top; a sheet where that would put one ahead of rules that come before it, as
          {" "}<code>@import "./a.css"; @import url(https://cdn.example/x.css);</code>, keeps its
          {" "}<code>@import</code>s, and the build says so.
        </p>
        <p data-since="0.5.0">
          The <code>@font-face</code> rules of such a sheet, as a font package's, which can be half
          of it, are written to a sheet of their own, as <code>src/index.fonts.1a2b3c4d.css</code>,
          linked at the end of the page's <code>{"<body>"}</code>, where it does not hold up the
          first paint as the head's sheets do, and preloaded from the head, so that the fonts load
          as early as before. They only declare fonts, so every rule applies as before; the text in
          such a font shows in a fallback face until the font has loaded, as it does anyway with{" "}
          <code>font-display: swap</code>. So they are moved only if each of them has{" "}
          <code>font-display: swap</code>, as Fontsource's do, and is not inside an{" "}
          <code>@media</code>, <code>@supports</code> or <code>@layer</code>. The links need no
          script, so a Content-Security-Policy without <code>'unsafe-inline'</code> allows them.
          The same goes for a package's sheet that a module imports, as{" "}
          <code>import "@fontsource/inter/700.css"</code>, which the head would link: once it
          matches the hash <code>js.importmap.json</code> records, its <code>@font-face</code>{" "}
          rules are written to <code>@udone/css/@fontsource/inter/700.fonts.1a2b3c4d.css</code>,
          and the head links what is left of it, if anything. Each of these links carries the
          integrity of the file it names.
          This is done only on a page that shows something before its scripts run, as a splash or
          a heading: one whose <code>{"<body>"}</code> holds text, or an element besides its
          scripts and the empty element they draw into, as <code>{'<div id="root"></div>'}</code>.
          A page its script draws has nothing to paint sooner, and would only start later, so its
          sheets stay whole; so does a sheet the page links under a <code>media</code> condition.
        </p>
        <p>
          The output holds everything the page loads, packages included, so a host that serves from
          a CDN, as Cloudflare Pages, Netlify and Vercel do, serves the packages from near each
          visitor along with the app, and the page needs no other server.
        </p>
      </div>

      <h2>Not implemented yet</h2>
      <ul>
        <li>
          <code>add &lt;package&gt;</code>, and <code>tidy -u</code> for a single package
        </li>
        <li>
          Source maps in the output of <code>build</code>
        </li>
      </ul>
    </>
  );
}
