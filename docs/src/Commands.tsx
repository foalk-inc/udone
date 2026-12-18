import { For } from "solid-js";
import type { JSX } from "@solidjs/web";
import CodeBlock from "./components/CodeBlock.tsx";

const usage = `udone new [flags] DIR
udone dev [flags] [DIR]
udone build [flags] [DIR]
udone check [flags] [DIR]
udone test [flags] [DIR]
udone shot [flags] [DIR] [ROUTE...]
udone env [flags] [DIR]
udone tidy [flags] [DIR]
udone version`;

interface Command {
  readonly name: string;
  readonly body: JSX.Element;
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
      "Makes dependencies in package.json match what src imports, then locks and records them: fetches and verifies the packages, then writes js.lock and js.importmap.json. A package js.lock already holds keeps its version; a new one gets the newest version old enough. With -u, every package is resolved again, to the newest version package.json allows: the only way versions you already have go up. devDependencies are left alone. From 0.5.0, the tests below src, named as a_test.ts, a.test.tsx or a.spec.ts, are not read for what to add: a package only they import goes in devDependencies by hand, if check is to find its types. A dependency they still mention is kept. Run it after changing package.json by hand.",
  },
  {
    name: "check",
    body: (
      <>
        Reports the app's type errors, one a line as path:line:col: message, and exits with 1
        when there are any, like go vet. It runs udonels, which holds TypeScript 7's compiler:
        udone downloads it from its own release the first time, checked against the release's
        SHA256SUMS, and puts it beside itself, or in the cache where it cannot write there;
        UDONELS names another. The app needs no tsconfig.json and no node_modules, and check
        writes nothing into it. Needs js.lock, as dev does. -baseline and -browsers, below, also
        check the web features the app uses, in its code, styles and HTML, against web-features,
        the data behind Baseline. See <a href="/getting-started">Type errors</a> in Getting
        started.
      </>
    ),
    since: "0.5.0",
  },
  {
    name: "test",
    body:
      'Runs the app\'s tests in a real browser, headless: the files below src named as a_test.ts, a.test.tsx or a.spec.ts. A test imports its API, import { test } from "udone:test", whose test takes what Deno.test takes: test(name, fn), test({ name, fn, ignore, only }), and t.step(name, fn) inside, all of them async if need be; so a Deno test moves by replacing Deno.test( with test( and adding the import. Assertions are the app\'s own, such as @std/assert. The tests and what they import are compiled and served as dev serves the app, so they run on the DOM, AudioContext, fetch and the rest of the browser as the page has them. Each file runs in a page of its own, with storage of its own, up to four at once. It prints how the tests went as go test does, ok or FAIL for each file and the tests that failed with their stacks and what they logged, and exits with 1 when one failed. The browser is chrome-headless-shell from Chrome for Testing, at a version udone pins with the SHA-256 of each platform\'s build: the first run downloads it, about 130 MB, checks it and keeps it in the cache, and -offline uses that one. udone starts it with a profile of its own, in English, and stops it and removes the profile when it ends, also on Ctrl-C. The one setting UDONE_BROWSER, the DevTools endpoint of a running Chromium (http://host:port or ws://…), runs the tests there instead, with the flags it was started with. See Testing. A test fails as in deno test when it throws anything, null too, or ends before a step it did not await; once a file\'s tests have ended, it waits for the timers they started, but for those of a test with sanitizeOps: false, so that one that throws fails it. A test file that imports what js.lock does not have fails alone, saying so; a module the tests import that does, such as a helper, stops the run, named. Needs js.lock, as dev does. For now it reads no files: a test that needs the file system stays with deno test.',
    since: "0.6.0",
  },
  {
    name: "shot",
    body:
      "Writes a PNG of each route it is given, such as / or /milestones (/ when none is), as a headless browser shows the page: the browser udone test drives, chrome-headless-shell or the one UDONE_BROWSER names. The app is served as dev serves it, or with -build as a static host serves dist, so a route with no file of its own gets index.html, as on the host; one the server answers with an error, such as 404, fails. Each page loads at a viewport of 1280 by 800 (-width, -height), at device scale 2 (-scale), in the light color scheme or with -dark the dark one, and is shot once it has gone 500 ms with no requests and its fonts have loaded, from top to bottom however tall. A route's shot is named after it, / as index.png, /milestones as milestones.png and /docs/a as docs/a.png, in the app's directory or the one -o names; -o a.png names the file of a single route. Requests that failed in the browser are printed. Several routes run in one browser, each in a page with storage of its own. In Git Bash, which rewrites arguments that start with /, set MSYS_NO_PATHCONV=1.",
    since: "0.6.0",
  },
  {
    name: "env",
    body:
      "Prints the app as appenv JSON for udonels and other tools: where its packages are in the cache, the package that gives its JSX its types, and its plugins. It fetches the packages first. udonels asks for it when it runs by itself, as when it serves an editor or prints a package with udonels doc; udone check and dev hand it over. -web-features fetches web-features too.",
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
      "Writes the app as static files for any host and base path. TSX, TS and JSX under src are compiled to .js, and the app's own modules are bundled into one file per page, and from 0.6.0 split at import(): a module only an import() reaches loads, with its packages and style sheets, when the import() runs (see Split at import(), below). Packages stay imports of the file that needs them, so they run before its modules; before 0.6.0 a package only an import() needs loads with the page. Before 0.5.0 the other files are copied, except package.json, js.lock, js.importmap.json, tsconfig.json, node_modules, dist and dotfiles; from 0.5.0 the output holds only what the page refers to and the files asked for by a fixed URL, as What goes into the output says, and never vite.config.*, other package managers' lockfiles such as package-lock.json, or the tests below src, such as a_test.ts, a.test.tsx and a.spec.ts. An -out inside the app, such as the default, is emptied first; one outside it is written over. The output is for production: no dev checks and no hot module code, with the compiled TSX and the CSS under src minified. index.html declares the modules the page always loads with modulepreload, so the browser need not find them one import at a time: the packages' with their hashes. Packages load through the recorded import map, using their production files, and are never bundled with the app: one file per package file, and from 0.5.0 one module for the files that only one entry of a package reaches (see What udone does). build writes them into the output below udone/npm/ (@udone/npm/ before 0.5.0), minified, with their license comments kept in each file before 0.6.0 and from 0.6.0 gathered in udone/licenses.txt instead (see What goes into the output), so the page loads them from its own host and nothing from a third party: each file must match its recorded hash before it is minified, and the page checks it against the hash of the file as written. With the commonjs plugin, build also makes each CommonJS file an ES module, so the page needs no loader, and leaves out the files that only pass on another file's exports once NODE_ENV is production, such as react/index.js. build fetches the package files into the cache if they are not there yet. Reads js.lock and js.importmap.json and fails if they are out of date; never rewrites them. From 0.5.0, with the prerender experiment, build also writes each page's first render into its HTML, rendered in a headless browser: see Experiments.",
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
      "The cache directory, global and outside the app. Default: udone in your user cache directory, or UDONE_CACHE. It only makes things faster: when it holds the locked packages, dev serves them locally. build reads the packages from it, fetching them first if needed, and keeps them there minified, so that the next build of the same packages does not minify them again.",
  },
  {
    name: "-cdn",
    value: "url",
    body:
      "dev only: where the browser loads packages that are not cached. Default: https://cdn.jsdelivr.net/npm/.",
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
    name: "-run",
    value: "regexp",
    body:
      "test only: run only the tests whose names match this regular expression, in the syntax Go and JavaScript share. One the browser does not read, such as (?i)a, fails each file, saying so.",
    since: "0.6.0",
  },
  {
    name: "-timeout",
    value: "duration",
    body: "test only: fail a test file whose tests have not all ended in this time. Default: 1m. 0: no limit.",
    since: "0.6.0",
  },
  {
    name: "-parallel",
    value: "n",
    body: "test only: how many test files run at once, each in a page of its own. Default: up to 4.",
    since: "0.6.0",
  },
  {
    name: "-o",
    value: "path",
    body: "shot only: the directory the shots go to, or, for one route, a file ending in .png. Default: DIR.",
    since: "0.6.0",
  },
  {
    name: "-width",
    value: "n",
    body: "shot only: the viewport's width in CSS pixels, as a phone's 375. Default: 1280.",
    since: "0.6.0",
  },
  {
    name: "-height",
    value: "n",
    body:
      "shot only: the viewport's height in CSS pixels, which 100vh and the like see; the shot still covers the full page. Default: 800.",
    since: "0.6.0",
  },
  {
    name: "-scale",
    value: "n",
    body:
      "shot only: the device's pixel ratio, so a shot is this many times its CSS pixels across. Default: 2.",
    since: "0.6.0",
  },
  {
    name: "-dark",
    value: "",
    body: "shot only: prefer the dark color scheme, as prefers-color-scheme: dark.",
    since: "0.6.0",
  },
  {
    name: "-build",
    value: "",
    body:
      "shot only: shoot the built output in DIR/dist, served as a static host serves it, rather than the app as dev serves it. Run udone build first.",
    since: "0.6.0",
  },
  {
    name: "-template",
    value: "name",
    body: "new only: the app it writes, react, preact or solid. Default: react.",
    more: { text: "Also lit or vanilla, plain TypeScript.", since: "0.6.0" },
  },
  {
    name: "-min-age",
    value: "duration",
    body:
      "Skip versions published more recently than this when choosing versions. Default: 24h. 0 turns it off.",
  },
  {
    name: "-v",
    value: "",
    body: "Also log every request and fetched package.",
    more: {
      text: "With test: print each test as it runs and ends, and what it logs, as go test -v does.",
      since: "0.6.0",
    },
  },
  {
    name: "-offline",
    value: "",
    body:
      "Make no request: use only what the cache holds, and fail naming the first thing it lacks. tidy works while js.lock already holds every package the app imports; dev serves every package from the cache, never from -cdn; build takes the packages from the cache, as it always writes them into its output. Run the command once online first, so that the cache holds what it needs; check also needs the packages of types, which only check fetches.",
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
              <dd data-since={"since" in flag ? flag.since : undefined}>
                {flag.body}
                {"more" in flag && <span data-since={flag.more.since}> {flag.more.text}</span>}
              </dd>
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
          A style sheet is written under its own name only if something refers to it by that name,
          as another sheet's <code>@import</code> does, and a plain <code>.js</code> under{" "}
          <code>src</code> only if something names it by URL, as a worker's{" "}
          <code>new URL()</code> does.
        </p>
        <p data-since="0.6.0">
          The chunks <code>build</code> splits the app into at <code>import()</code> are named the
          same way, as <code>src/pages/Settings.1a2b3c4d.js</code>. They import each other by
          names the import map points at these files, as{" "}
          <code>@udone/chunk/src/pages/Settings.js</code>, so a change to one chunk renames only
          that chunk, and index.html. A chunk loads a style sheet only it imports by the sheet's
          name with its hash too, so a returning visitor does not ask the host for that either.
        </p>
        <p>
          The output holds everything the page loads, packages included, so a host that serves from
          a CDN, as Cloudflare Pages, Netlify and Vercel do, serves the packages from near each
          visitor along with the app, and the page needs no other server.
        </p>
      </div>

      <div data-since="0.6.0">
        <h2>Split at import()</h2>
        <p>
          <code>build</code> writes the page's file with the modules its entry reaches through
          static imports, and splits off what only an <code>import()</code> reaches, such as the
          pages of a router's <code>lazy(() =&gt; import("./pages/Settings.tsx"))</code>. The
          first page loads none of it, nor the packages and style sheets only it imports. The{" "}
          <code>import()</code> loads it, and starts fetching its chunks, their packages and their
          style sheets at once, the sheets in the order the modules import them; the chunk's
          modules run once its sheets have loaded, and the <code>import()</code> fails if one
          cannot.
        </p>
        <p>
          What it fetches at once includes every package file the module reaches that the first
          page has not loaded, not only the packages its chunks import: the files those import,
          and theirs, which the browser would otherwise find one import at a time.{" "}
          <code>tidy</code> lists them in js.importmap.json, under <code>lazy</code>, by the module
          an <code>import()</code> loads, and the <code>import()</code> declares them with{" "}
          <code>modulepreload</code> and their hashes, as index.html declares the first page's.
        </p>
        <p>
          The modules run in the order the browser would run them unbundled, and each runs once.
          A module that awaits at the top holds up the modules after it in its chunk, as in one
          bundle, where unbundled only the modules that import it would wait.
          Modules that the same <code>import()</code>s reach are one chunk, so a chunk's modules
          always run together, in a row; a module that runs code between two of them, in any of
          those <code>import()</code>s, cuts the chunk there. A module shared by two pages is in a
          chunk of its own: a page can be several small files, which load at the same time.
        </p>
        <p>
          A module that only declares what it exports, as most components do, cuts nothing: it
          does nothing when it runs, so it may run earlier or later than unbundled, as long as it
          runs after what it imports and before what imports it. It counts as such when, with its
          imports taken out, esbuild finds nothing in it to keep: no call at the top but of what
          is marked pure, as Solid's compiler marks its <code>template()</code>; no read at the
          top of a binding it imports, even by <code>typeof</code>, for the module that exports
          it may change it; no import of a package or URL the page's own modules do not import,
          for the first import of one runs it; no import for side effects alone; and no style
          sheet, whose place in the cascade depends on when it loads. Solid's{" "}
          <code>delegateEvents()</code> counts only for events the page's own modules do not
          delegate: for those they do, it does nothing.
        </p>
        <p>
          The page stays one file, as before, when it has several entry scripts, when modules
          that only an <code>import()</code> reaches import each other in a circle, or when a
          module other than the entry awaits at the top.
        </p>
      </div>

      <div data-since="0.5.0">
        <h2>What goes into the output</h2>
        <p>
          <code>build</code> writes <code>index.html</code> and what the page refers to: the
          scripts, style sheets and files that <code>index.html</code> names in{" "}
          <code>src</code>, <code>href</code>, <code>srcset</code> and its styles'{" "}
          <code>url()</code>; what the app's modules import, or name with{" "}
          <code>new URL("./logo.svg", import.meta.url)</code> or <code>import.meta.resolve()</code>;
          what the style sheets name with <code>url()</code> and <code>@import</code>; and the icons
          of a web app manifest the page links. A template, as{" "}
          <code>{"new URL(`./tags/${name}.svg`, import.meta.url)"}</code>, takes every file it
          matches, each value matching within one directory. A <code>&lt;meta&gt;</code> image,
          which must be an absolute URL, as <code>https://example.com/og.png</code>, names the file
          at its path. The packages and udone's own files below <code>@udone</code> go in too.
        </p>
        <p data-since="0.6.0">
          The packages' license comments, those esbuild calls legal comments (
          <code>{"/*! … */"}</code>, <code>{"//!"}</code>, and comments with <code>@license</code>{" "}
          or <code>@preserve</code>), are not in the files the page loads: <code>build</code>{" "}
          writes them into <code>udone/licenses.txt</code>, each under the name and version of its
          package, as <code>react@19.2.0:</code>, and each once, so the notices ship with the app
          and the page does not download them. Nothing loads the file, and there is none when no
          package has such a comment. The app's own modules keep no legal comments, as before.
        </p>
        <p>
          So do these files beside <code>index.html</code>, which something asks for by a fixed URL
          though the page need not name them: <code>favicon.ico</code>,{" "}
          <code>apple-touch-icon.png</code> and <code>apple-touch-icon-precomposed.png</code>,
          which browsers fetch when the page names no icon; <code>robots.txt</code>, with the
          sitemaps it names, <code>ads.txt</code> and <code>app-ads.txt</code>, which crawlers
          fetch; <code>_headers</code>, <code>_redirects</code>, <code>_routes.json</code>,{" "}
          <code>_worker.js</code>, <code>404.html</code> and <code>CNAME</code>, which Cloudflare
          Pages, Netlify and GitHub Pages read; and everything below <code>.well-known</code>, such as{" "}
          <code>security.txt</code> and <code>assetlinks.json</code>.
        </p>
        <p>
          Nothing else goes in: not <code>README.md</code>, the config of other tools, scripts or
          test data. <code>build</code> lists what it left out at the top of the app. There is no{" "}
          <code>public</code> directory: put an image beside the module that uses it, and import it
          or name it with <code>new URL()</code>. <code>dev</code> serves the same files, and
          answers the rest with a 404 that says why.
        </p>
        <p>
          <code>build</code> checks what <code>index.html</code> loads, by a script's or an
          image's <code>src</code> or a <code>&lt;link&gt;</code>'s <code>href</code>, such as a
          style sheet, an icon or a web app manifest. It stops for a file that the app has where
          the page will not find it, naming the link and where the file is: under Vite's{" "}
          <code>public/</code>, as <code>public/manifest.webmanifest</code> for{" "}
          <code>/manifest.webmanifest</code>, which goes beside <code>index.html</code>; or a file
          udone reads, as <code>package.json</code>. It stops too for a link to a module under{" "}
          <code>src</code> that is compiled but is not one of the page's module scripts, as{" "}
          <code>&lt;link rel="modulepreload" href="/src/lazy.tsx"&gt;</code>: build bundles it and
          writes no file of it. It warns of a file the app does not have, as your host may serve it.{" "}
          <code>dev</code> warns of all of them, once each, saying which stop the build.
        </p>
        <p>
          A URL in a string is not followed, as <code>register("/sw.js")</code>'s. To register a
          service worker for the whole site, put <code>sw.js</code> beside{" "}
          <code>index.html</code> and name it from a module under <code>src</code>, as{" "}
          <code>{'register(new URL("../sw.js", import.meta.url))'}</code>, which resolves to{" "}
          <code>/sw.js</code>, so that its scope is the root.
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
