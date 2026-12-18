import CodeBlock from "./components/CodeBlock.tsx";

const test = `import { test } from "udone:test";
import { assertEquals } from "@std/assert";
import { add } from "./math.ts";

test("adds", () => {
  assertEquals(add(2, 2), 4);
});`;

const output = `$ udone test
ok  	src/math_test.ts	0.369s
ok  	src/ui/dom.test.ts	0.406s`;

const workflow = `steps:
  - uses: actions/checkout@v7
  - run: |
      curl -fsSL https://udone.dev/install.sh | sh
      echo "$HOME/.udone/bin" >> "$GITHUB_PATH"
  - run: udone test`;

const remote = `chromium --headless --remote-debugging-port=9222 \\
  --autoplay-policy=no-user-gesture-required --lang=en-US
UDONE_BROWSER=http://127.0.0.1:9222 udone test`;

export default function Testing() {
  return (
    <>
      <p>
        <code>udone test</code>{" "}
        runs the app's tests in a real browser, headless: the files below <code>src</code>{" "}
        named as <code>a_test.ts</code>, <code>a.test.tsx</code> or <code>a.spec.ts</code>. They
        and what they import are compiled and served as <code>dev</code>{" "}
        serves the app, so they run on the DOM, <code>AudioContext</code>,{" "}
        <code>fetch</code> and the rest of the browser as the page has them. A test imports{" "}
        <code>test</code> from <code>"udone:test"</code>, which takes what{" "}
        <code>Deno.test</code> takes.
      </p>
      <CodeBlock code={test} label="src/math_test.ts" />
      <CodeBlock code={output} label="Output" />

      <h2>Where the tests run</h2>
      <p>
        One setting says where: <code>UDONE_BROWSER</code>, the DevTools endpoint of a running
        Chromium, either <code>http://host:port</code> or its WebSocket URL,{" "}
        <code>ws://host:port/devtools/browser/…</code>. There is no flag for it and no field in{" "}
        <code>package.json</code>, so there is nothing to override.
      </p>
      <p>
        Unset, which is what most need, udone runs chrome-headless-shell from{" "}
        <a href="https://googlechromelabs.github.io/chrome-for-testing/">Chrome for Testing</a>:
        the headless build of Chrome, which opens a page several times as fast as the full
        browser does. udone pins its version, and the SHA-256 of the build for each platform
        (Linux x64, macOS on ARM and Intel, Windows x64, which Windows on ARM runs too). The
        first <code>udone test</code>{" "}
        downloads it, about 130 MB, checks it against that hash, and keeps it in udone's cache,
        so the tests run in the same build on every machine. A new udone may pin a newer one.
        With <code>-offline</code>, the one in the cache is used. udone starts it with a profile of
        its own, in English whatever the machine's language, with audio allowed to start without
        a click and pages in the background not slowed, and stops it when the tests end, also on
        Ctrl-C. Linux on ARM has no such build: set <code>UDONE_BROWSER</code> there.
      </p>
      <p>
        A browser that <code>UDONE_BROWSER</code>{" "}
        names was started by someone else, so udone cannot choose its flags, and leaves it
        running at the end. Start it with the flags your tests need, such as{" "}
        <code>--autoplay-policy=no-user-gesture-required</code> for audio, and{" "}
        <code>--lang=en-US</code> for what <code>Intl</code> gives. It must reach udone's test
        server, which listens on <code>127.0.0.1</code>, so it runs on the same machine; one that
        does not reach it stops the run within seconds, saying so. Pages a run leaves when it is
        stopped are closed with udone's connection.
      </p>
      <CodeBlock code={remote} label="A browser of your own" />

      <h2>In CI</h2>
      <p>
        Nothing to configure, and no step for the browser: the job installs udone and runs{" "}
        <code>udone test</code>, which downloads the shell. On GitHub's <code>ubuntu-latest</code>, a suite of 151 test files took 4 to 12
        seconds this way, the download and unpacking included (about 3 seconds), against 24 to 35
        seconds in the full Chrome the runner has. Caching the shell between jobs does not pay
        off: restoring the cache takes as long as the download.
      </p>
      <CodeBlock code={workflow} label=".github/workflows/test.yml" />

      <h2>The sandbox on Linux</h2>
      <p>
        Chrome's sandbox on Linux needs unprivileged user namespaces, and chrome-headless-shell
        comes with no setuid helper and no AppArmor profile to stand in for them. Ubuntu 24.04,
        and GitHub's <code>ubuntu-latest</code>{" "}
        with it, allows those namespaces only to programs with a profile, so the shell would crash
        at once. Where the system forbids them, or udone runs as root, as in many containers, or
        under a seccomp filter, as in a Docker container, whose default filter refuses the
        namespaces to a user who is not root, udone starts the browser with{" "}
        <code>--no-sandbox</code> and says so in one line. Should the browser still find no
        sandbox it can use, udone says how to allow the namespaces, or to start a browser of your
        own for <code>UDONE_BROWSER</code>.
        Elsewhere, as on Windows, macOS and most Linux desktops, the sandbox stays.
      </p>
      <p>
        What the browser runs is your own tests and the packages in your <code>js.lock</code>, the
        code <code>udone dev</code>{" "}
        already serves to your everyday browser, and that test runners on Node.js or Deno run with
        all your permissions. To keep the sandbox on such a system, allow the namespaces:{" "}
        <code>sudo sysctl -w kernel.apparmor_restrict_unprivileged_userns=0</code>.
      </p>
      <p>
        A slim container may also lack libraries the shell links to. If it exits before it
        listens, udone prints what it said, which names the missing library. When a module does
        not load, udone prints the requests of its page that failed in the browser, with why, such
        as <code>net::ERR_CONNECTION_RESET</code>.
      </p>
    </>
  );
}
