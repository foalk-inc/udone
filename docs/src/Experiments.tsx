import CodeBlock from "./components/CodeBlock.tsx";

const turnOn = `{
  "udone": {
    "plugins": ["react"],
    "experiments": ["prerender"]
  }
}`;

const unlinked = `{
  "udone": {
    "experiments": ["prerender"],
    "prerender": ["/404", "/thanks"]
  }
}`;

const output = `$ udone build
prerendered 3 pages in 1.4s
built /home/me/app/dist`;

const written = `dist/
├── index.html          /
├── about/index.html    /about
└── docs/start/index.html   /docs/start`;

export default function Experiments() {
  return (
    <>
      <p>
        An experiment is something udone can do that is not settled yet. You turn it on by its
        name in <code>package.json</code>, next to <code>plugins</code>, as Go's{" "}
        <code>GOEXPERIMENT</code> does. An experiment may change, or go, in any release; once one
        becomes what udone always does, naming it only earns a warning that it is no longer
        needed, and so does a name udone does not know. Neither stops a command.
      </p>
      <CodeBlock code={turnOn} label="package.json" />

      <h2>prerender</h2>
      <p>
        A page built by udone shows nothing until its scripts have arrived and run. With{" "}
        <code>prerender</code>, <code>udone build</code>{" "}
        writes each page's first render into its HTML, so the page shows as soon as the HTML
        arrives. The scripts then load as before and take the page over: it shows at once, and
        answers clicks a little later, when they have run.
      </p>
      <CodeBlock code={output} label="Output" />
      <p>
        <code>build</code> serves what it wrote from a local server and opens each page in a
        headless browser: chrome-headless-shell, at the version udone pins, downloaded from
        Chrome for Testing into the cache the first time and checked against its hash. To use a
        Chromium already running instead, such as one in a CI service container, set{" "}
        <code>UDONE_BROWSER</code>{" "}
        to its DevTools endpoint, <code>ws://host:port/devtools/browser/…</code>{" "}
        or <code>http://host:port</code>. The app's own router runs there, so any router
        works. A page counts as rendered once it has loaded, no request is in flight, and its DOM
        has not changed for 200 ms. What the app rendered into its element, the empty element
        with an id in <code>index.html</code>, such as <code>&lt;div id="root"&gt;&lt;/div&gt;</code>,
        is written into that element, and the title the page set into{" "}
        <code>&lt;title&gt;</code>. The rest of the page is the build's: the import map, its
        integrity and the <code>modulepreload</code> links are as they were.
      </p>

      <h3>Which pages</h3>
      <p>
        <code>build</code> renders <code>/</code>, follows the page's links,{" "}
        <code>&lt;a href&gt;</code>, to the app's other pages, renders those, and so on until no
        link leads to a new one. It leaves out links to other sites, files that are not pages,
        such as <code>/logo.svg</code>, and the part after <code>#</code> or <code>?</code>. A page
        no link leads to, such as one for errors, is listed in <code>udone.prerender</code>, by
        its path. It renders 500 pages at most, and warns when the app has more.
      </p>
      <CodeBlock code={unlinked} label="package.json" />
      <p>
        Each page is written where a static host looks for it: <code>/</code> into{" "}
        <code>dist/index.html</code>, and <code>/about</code> into{" "}
        <code>dist/about/index.html</code>, its URLs pointed at the same files from there. Your{" "}
        <code>index.html</code> is never changed.
      </p>
      <CodeBlock code={written} label="dist" />

      <h3>When a page does not render</h3>
      <p>
        A page that throws an error nothing catches, renders nothing, or has not finished within
        15 s is written as <code>build</code> writes it without the experiment, and{" "}
        <code>build</code>{" "}
        warns, naming the page and why. So does every page when no browser can be had, offline
        with none in the cache say. The build does not fail.
      </p>

      <h3>This is not hydration</h3>
      <p>
        The app starts as it always does, and draws its page in place of what was written: React
        and Preact do so themselves, and for Solid, which adds to what its element holds, a script
        of udone's removes the written content once the app has drawn, before the browser shows a
        frame. Your code needs no change, and the page never shows empty. But the written page is
        only a picture until then: a click does nothing, and what is typed into a field before the
        scripts run is lost when the app draws its own. The page is rendered once, at build time,
        in a browser 800 px wide, so content that depends on the visitor, the date or the screen
        shows as it was then, until the app draws it again. Styles a script adds at run time, as
        CSS-in-JS libraries do, are not written, and a request that never ends, such as an{" "}
        <code>EventSource</code>, keeps a page from counting as rendered.
      </p>

      <h2>packages</h2>
      <p>
        With <code>packages</code> in <code>udone.experiments</code>, an app can depend on an
        ESM package straight from a git tag, using its canonical host/path name:{" "}
        <code>"github.com/owner/repo": "git:^0.1.0"</code>, without publishing to npm.{" "}
        <span data-since="0.6.0">
          Packages in a monorepo subdirectory work the same way ({" "}
          <code>"github.com/owner/mono/packages/ui": "git:^0.1.0"</code>, tagged{" "}
          <code>packages/ui/v0.1.0</code>, with <code>"name"</code> in{" "}
          <code>package.json</code> the same canonical name).
        </span>{" "}
        <code>udone tidy</code> discovers the repository
        root, resolves the tag, fetches the files over git smart HTTP (
        <code>git-upload-pack</code>) from any HTTPS git host (GitHub, GitLab, Codeberg, or
        self-hosted), and records the commit and an{" "}
        <code>h1:</code> hash of the extracted files in <code>js.lock</code>; <code>dev</code>{" "}
        and <code>build</code> compile its TypeScript on unpack while <code>udone check</code>{" "}
        reads its types from source.{" "}
        <span data-since="0.6.0">
          A private repository works with no setup in udone: with a <code>~/.netrc</code>{" "}
          (<code>_netrc</code> on Windows, or the file <code>NETRC</code> names), its{" "}
          <code>machine</code> entry for the host is sent over HTTPS (as in Go, a{" "}
          <code>default</code> entry is not, since a dependency can name any host), and when the host still
          answers 401, 403 or 404, udone asks your <code>git</code> instead, so its SSH keys,{" "}
          <code>insteadOf</code> rules and credential helpers (Git Credential Manager, the
          macOS Keychain, <code>gh auth</code>) reach it. That git never prompts, and udone
          checks the files it fetches against the same <code>h1:</code> hash.
        </span>{" "}
        Running <code>udone check</code> in a package whose{" "}
        <code>package.json</code> declares <code>exports</code> also checks its exports,
        dependencies and ESM shape before tagging.
      </p>
    </>
  );
}
