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

const gitDep = `{
  "dependencies": { "github.com/owner/repo": "git:^0.1.0" },
  "udone": { "experiments": ["packages"] }
}`;

export default function Experiments() {
  return (
    <>
      <p>
        An experiment is a feature that is not settled yet, turned on by name in{" "}
        <code>package.json</code>, as Go's <code>GOEXPERIMENT</code> does. It may change or go in
        any release. An unknown or retired name only warns.
      </p>
      <CodeBlock code={turnOn} label="package.json" />

      <h2>prerender</h2>
      <p>
        <code>udone build</code> writes each page's first render into its HTML, so the page shows
        as soon as the HTML arrives; the scripts then load and take over. The app's own router
        runs in a headless browser: chrome-headless-shell, which udone pins and downloads the
        first time, or the Chromium whose DevTools endpoint <code>UDONE_BROWSER</code> names.
      </p>
      <CodeBlock code={output} label="Output" />
      <p>
        It starts at <code>/</code> and follows the app's links, up to 500 pages, writing{" "}
        <code>/about</code> to <code>dist/about/index.html</code>. List pages no link reaches in{" "}
        <code>udone.prerender</code>:
      </p>
      <CodeBlock code={unlinked} label="package.json" />
      <p>
        A page that throws, renders nothing or takes over 15 s is written as without the
        experiment, with a warning; the build does not fail.
      </p>
      <p>
        This is not hydration: the app draws its page anew over the written one, so your code
        needs no change. Until the scripts run, clicks do nothing and typing is lost. The page is
        rendered once, 800 px wide, so content that depends on the visitor, date or screen shows
        as it was at build time. Styles added by CSS-in-JS at run time are not written.
      </p>

      <h2 data-since="0.6.0">packages</h2>
      <p data-since="0.6.0">
        Depend on an ESM package straight from a git tag, without publishing to npm, by its
        host/path name. <code>tidy</code> fetches it from any HTTPS git host and locks the commit
        and a hash of its files; <code>dev</code> and <code>build</code> compile its TypeScript,
        and a Solid package's JSX with Solid's compiler, as an app's.{" "}
        <code>udone check</code> in a package whose <code>package.json</code> declares{" "}
        <code>exports</code> checks it is ready to tag, and with <code>-v</code> lists the files a
        tag would ship. A package in a monorepo
        subdirectory works the same way: <code>"github.com/owner/mono/packages/ui"</code>, tagged{" "}
        <code>packages/ui/v0.1.0</code>. A private repository needs no setup in udone: it uses the
        host's <code>machine</code> entry in <code>~/.netrc</code>, then falls back to your{" "}
        <code>git</code>, so its SSH keys and credential helpers work.
      </p>
      <div data-since="0.6.0">
        <CodeBlock code={gitDep} label="package.json" />
      </div>
    </>
  );
}
