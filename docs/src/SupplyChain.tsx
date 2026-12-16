import { For } from "solid-js";
import KnownLimits from "./components/KnownLimits.tsx";

interface Check {
  readonly what: string;
  readonly by: string;
  readonly against: string;
  readonly when: string;
  readonly since?: string;
}

// checks are what is verified, by whom, against what, and when: every hash on
// the way from npm to the page.
const checks: readonly Check[] = [
  {
    what: "A package's tarball",
    by: "udone",
    against:
      "its sha512 in js.lock, which tidy took from the registry's dist.integrity when it resolved the version",
    when: "Each download, and each time udone reads it from the cache again",
  },
  {
    what: "Each package file the page loads in dev",
    by: "The browser",
    against:
      "its sha384 in the import map, from js.importmap.json, which tidy computed from the files of the verified tarball",
    when: "Each load, whether the file comes from the cache or from the CDN; the commonjs plugin's loader fetches its files with the same hashes",
  },
  {
    what: "A CommonJS file dev serves from the cache as an ES module",
    by: "udone",
    against:
      "its sha384 in js.importmap.json, before it makes the module, which the browser then loads without a hash",
    when: "Each run of dev, the first time it serves the module",
    since: "0.5.0",
  },
  {
    what: "Each package file build writes",
    by: "udone, then the browser",
    against:
      "js.importmap.json, before build minifies the file in the cache, and then a hash of the file build wrote, in the page's import map or on the link that preloads it",
    when: "Each build, and each load of the built page",
  },
  {
    what: "Tailwind's standalone executable",
    by: "udone",
    against:
      "its SHA-256, pinned in js.importmap.json from the sha256sums.txt of Tailwind's release when tidy first pinned it",
    when: "When it is downloaded into the cache",
  },
  {
    what: "udone",
    by: "The installers and udone upgrade",
    against: "the SHA256SUMS of udone's own release",
    when: "When it is downloaded",
  },
  {
    what: "udonels, which check runs",
    by: "udone",
    against: "the SHA256SUMS of udone's own release",
    when: "When udone downloads it beside itself",
    since: "0.5.0",
  },
  {
    what: "web-features, the data of check's Baseline",
    by: "udone",
    against: "a version and sha512 that udone pins",
    when: "When it is downloaded into the cache",
    since: "0.5.0",
  },
];

export default function SupplyChain() {
  return (
    <>
      <p>
        udone runs no code from a package on your machine, writes no <code>node_modules</code>,
        and has the browser check every package file against a hash that comes from the package's
        npm tarball. This page says exactly what is checked, by whom, against what, and what is
        not.
      </p>

      <h2>What never runs on your machine</h2>
      <ul>
        <li>
          Install scripts: <code>preinstall</code>, <code>install</code>,{" "}
          <code>postinstall</code> and the like. udone unpacks a tarball and never runs anything
          in it.
        </li>
        <li>
          Any other code of a package. esbuild compiles and minifies package files without running
          them, and <code>check</code> only reads their types. A package's code runs in the
          browser, as part of your app, and nowhere else.
        </li>
        <li>Third-party build plugins: udone has none to run.</li>
      </ul>

      <h2>When versions change</h2>
      <ul>
        <li>
          Only <code>tidy</code> chooses versions, and only for a package that{" "}
          <code>js.lock</code> does not hold yet; <code>tidy -u</code> chooses them all again.{" "}
          <code>dev</code> and <code>build</code> never rewrite <code>js.lock</code>.
        </li>
        <li>
          When choosing, versions published less than <code>-min-age</code> ago (24 hours by
          default) are skipped, so a version that is pulled soon after it is published, as a
          hijacked one often is, is not chosen.
        </li>
        <li>
          <code>js.lock</code> and <code>js.importmap.json</code> are committed, so a change to a
          version or a hash shows in review.
        </li>
      </ul>

      <h2>What is checked</h2>
      <dl class="def-list">
        <For each={checks}>
          {(check) => (
            <>
              <dt data-since={check.since}>{check.what}</dt>
              <dd data-since={check.since}>
                <strong>{check.by}</strong>, against {check.against}. {check.when}.
              </dd>
            </>
          )}
        </For>
      </dl>
      <p data-since="0.5.0">
        Which hash is used where: <code>js.importmap.json</code> keeps a sha384 of each package
        file as published, which <code>dev</code>'s import map carries and which{" "}
        <code>build</code> checks the file in the cache against. The files <code>build</code>{" "}
        writes, the minified package files and their style sheets, are new bytes, so it hashes
        them itself, with sha256, which is shorter in <code>index.html</code>: the page carries
        one hash for each, and they do not compress.
      </p>
      <p>
        A built app loads its packages from its own origin: <code>build</code> writes them into{" "}
        <code>dist</code>, so the CDN serves only <code>dev</code>.
      </p>

      <h2>What is not covered</h2>
      <KnownLimits>
        <ul>
          <li>
            What a tarball holds. A hash says a file is the one npm served when <code>tidy</code>{" "}
            resolved its version, not that the code is safe: a malicious version published by the
            package's own maintainer passes every check. <code>-min-age</code> and reviewing{" "}
            <code>js.lock</code> are what stand against it.
          </li>
          <li>
            The first resolution. Each hash goes back to the registry's metadata when{" "}
            <code>tidy</code> resolved the version, over HTTPS. udone does not check npm's
            provenance attestations or registry signatures.
          </li>
          <li>
            Your app's own code. <code>dev</code> serves <code>src</code> and{" "}
            <code>index.html</code> from your disk without a hash.
          </li>
          <li>
            Older browsers. The browser checks the import map's hashes from Chrome 127, Firefox 138
            and Safari 18. Browsers that support import maps but not their{" "}
            <code>integrity</code>, from Chrome 89, Firefox 108 and Safari 16.4, load the files
            without checking them; for a built app those files come from your own origin.
          </li>
          <li data-since="0.5.0">
            Fonts and images that a package's style sheet names. A browser checks hashes only for
            modules and style sheets, not for what a style sheet loads, so the page's import map
            leaves them out. <code>build</code> checks each against its hash in{" "}
            <code>js.importmap.json</code> before it writes it beside the sheet; <code>dev</code>{" "}
            serves them without a check.
          </li>
          <li>
            Files already in the cache. udone checks a tarball again each time it reads it, and{" "}
            <code>build</code> checks each file again, but it does not hash Tailwind's executable
            again each time it runs it.
          </li>
          <li>
            A release's own checksums. <code>SHA256SUMS</code> comes from the same release as the
            binary, so it catches a broken download, not a compromised release. The installer
            prints the <code>gh attestation verify</code> command that checks where udone was
            built.
          </li>
          <li>
            Availability. A hash cannot make a CDN answer.{" "}
            <span data-since="0.5.0">
              <code>-offline</code> runs on what the cache holds.
            </span>
          </li>
        </ul>
      </KnownLimits>
    </>
  );
}
