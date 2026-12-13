import { For } from "solid-js";
import ButtonLink from "../components/ButtonLink.tsx";
import FeatureGrid from "../components/FeatureGrid.tsx";
import type { Feature } from "../components/FeatureGrid.tsx";
import AgentPrompt from "../features/hero/AgentPrompt.tsx";
import Install from "../features/hero/Install.tsx";
import Terminal from "../features/hero/Terminal.tsx";
import Version from "../features/hero/Version.tsx";
import type { Line } from "../features/hero/Terminal.tsx";
import DemoFrame from "../features/demo/DemoFrame.tsx";
import Benchmarks from "../features/bench/Benchmarks.tsx";
import Footprint from "../features/bench/Footprint.tsx";

const repo = "https://github.com/foalk-inc/udone";
const docs = "https://docs.udone.dev";

const session: readonly Line[] = [
  { kind: "cmd", text: "udone new my-app" },
  { kind: "out", text: "wrote the react app in my-app" },
  { kind: "ok", text: "added react@^19.3.1" },
  { kind: "ok", text: "added react-dom@^19.3.1" },
  { kind: "out", text: "wrote package.json, js.lock, js.importmap.json" },
  { kind: "cmd", text: "cd my-app && udone dev" },
  { kind: "out", text: "ready  http://127.0.0.1:5199/" },
  { kind: "dim", text: "no node_modules · no install scripts · nothing bundled" },
];

const frameworks = [
  { name: "React", note: "as npm publishes it", class: "fw-react" },
  { name: "Preact", note: "with preact-compat", class: "fw-preact" },
  { name: "Solid", note: "official compiler", class: "fw-solid" },
] as const;

const features: readonly Feature[] = [
  {
    icon: "bolt",
    title: "Instant start",
    body:
      "No install step and nothing to pre-bundle. dev serves your files over native ESM the moment it starts, compiling each module as the browser asks for it.",
  },
  {
    icon: "layers",
    title: "Edits that keep state",
    body:
      "Saving applies the change in place. In Solid, components you did not touch keep their state; CSS swaps without a reload; errors show in the page.",
  },
  {
    icon: "globe",
    title: "Static, optimized output",
    body:
      "build writes plain files for any host and path: your code bundled and minified, and each package file minified beside it with its hash, declared up front with modulepreload.",
  },
];

const steps = [
  {
    title: "Write JS or TS, nothing else",
    body:
      "udone new writes the app and declares what it imports. package.json and js.lock are the whole setup.",
  },
  {
    title: "Compiled when the browser asks",
    body:
      "The dev server compiles each module when the browser asks for it, with Solid's own compiler or esbuild, inside one binary.",
  },
  {
    title: "Packages served as published",
    body:
      "Packages go to the browser as the npm package holds them, through an import map with a hash for every file. Packages are never bundled.",
  },
] as const;

const safety: readonly Feature[] = [
  {
    icon: "shield",
    title: "No install scripts, ever",
    body:
      "There is no postinstall, and no package code is evaluated on your machine to resolve, install or build.",
  },
  {
    icon: "box",
    title: "Every file checked",
    body:
      "Packages are verified against npm's sha512 integrity, and the browser checks each file against a sha384 hash before it runs it.",
  },
  {
    icon: "globe",
    title: "No telemetry",
    body:
      "udone talks to the npm registry and the CDN, and to nothing else. The dev server answers only to your own machine.",
  },
];

export default function Home() {
  return (
    <>
      <section class="hero">
        <div class="hero-copy">
          <p class="eyebrow">
            <Version /> A browser-native frontend toolchain
          </p>
          <h1 class="hero-title">
            Instant web apps.
            <br />
            <span class="accent-text">Just add code.</span>
          </h1>
          <p class="hero-lead">
            No Node.js. <strong class="name">udone</strong> builds React, Preact and Solid
            apps with native ES modules and import maps: no node_modules, no install scripts, and the
            browser does the rest.
          </p>
          <div class="hero-actions">
            <ButtonLink variant="primary" href={docs}>
              Get started
            </ButtonLink>
            <ButtonLink variant="ghost" href={repo}>
              View on GitHub
            </ButtonLink>
          </div>
        </div>
        <div class="hero-start">
          <Install />
          <p class="start-or">or</p>
          <AgentPrompt />
        </div>
        <div class="hero-terminal">
          <Terminal title="~/projects" lines={session} />
        </div>
      </section>

      <section class="frameworks" aria-label="Frameworks">
        <p>Works with the JS, TS, JSX and TSX you already write</p>
        <ul>
          <For each={frameworks}>
            {(fw) => (
              <li class={fw.class}>
                <strong>{fw.name}</strong>
                <span>{fw.note}</span>
              </li>
            )}
          </For>
        </ul>
      </section>

      <section class="section" aria-labelledby="dx-title">
        <p class="kicker">Developer experience</p>
        <h2 id="dx-title" class="section-title">npm packages, without node_modules</h2>
        <Footprint />
        <FeatureGrid items={features} />
      </section>

      <section class="section" id="demo" aria-labelledby="demo-title">
        <DemoFrame>
          <p class="kicker">Live</p>
          <h2 id="demo-title" class="section-title">One app, three frameworks</h2>
          <p class="section-lead">
            The same task app, built by <strong class="name">udone</strong> with React, Solid and
            Preact. Each one here is the real thing, loaded from this site as you watch.
            Add a task.
          </p>
        </DemoFrame>
      </section>

      <section class="section" aria-labelledby="bench-title">
        <p class="kicker">Measured</p>
        <h2 id="bench-title" class="section-title">Ten agents, ten copies of your app, no waiting</h2>
        <p class="section-lead">
          Coding agents work side by side, each in its own git worktree. With npm, every new
          worktree installs node_modules again before anything runs. With{" "}
          <strong class="name">udone</strong>, a worktree is just its files.
        </p>
        <p class="section-lead">
          Measured from <code>git worktree add</code> to the app's first page in a browser: the
          checkout, the install, the dev server and the page. The same React app, in{" "}
          <strong class="name">udone</strong> and in Vite 8 with each package manager.
        </p>
        <Benchmarks />
      </section>

      <section class="section" aria-labelledby="how-title">
        <p class="kicker">How it works</p>
        <h2 id="how-title" class="section-title">From your code to the browser, with nothing between</h2>
        <ol class="steps">
          <For each={steps}>
            {(step, i) => (
              <li class="step">
                <p class="step-number">0{i() + 1}</p>
                <h3>{step.title}</h3>
                <p>{step.body}</p>
              </li>
            )}
          </For>
        </ol>
        <pre class="code" aria-label="The import map udone writes into index.html">
          <code>
            <span class="t-punct">&lt;</span>
            <span class="t-tag">script</span> <span class="t-attr">type</span>
            <span class="t-punct">=</span>
            <span class="t-str">"importmap"</span>
            <span class="t-punct">&gt;</span>
            {"\n{\n  "}
            <span class="t-key">"imports"</span>
            {": {\n    "}
            <span class="t-key">"react"</span>
            {": "}
            <span class="t-str">"/@udone/cjs/react.js"</span>
            {",\n    "}
            <span class="t-key">"solid-js"</span>
            {": "}
            <span class="t-str">"https://cdn.jsdelivr.net/npm/solid-js@2.0.5/dist/solid.js"</span>
            {"\n  },\n  "}
            <span class="t-key">"integrity"</span>
            {": {\n    "}
            <span class="t-str">"https://cdn.jsdelivr.net/…/solid.js"</span>
            {": "}
            <span class="t-str">"sha384-…"</span>
            {"\n  }\n}\n"}
            <span class="t-punct">&lt;/</span>
            <span class="t-tag">script</span>
            <span class="t-punct">&gt;</span>
          </code>
        </pre>
      </section>

      <section class="section" aria-labelledby="safe-title">
        <p class="kicker">Safe by default</p>
        <h2 id="safe-title" class="section-title">Nothing runs that you did not write</h2>
        <p class="section-lead">
          npm packages can run code the moment you install them. With{" "}
          <strong class="name">udone</strong> they never get the chance: package code only ever runs in
          the browser, after the browser has checked it.
        </p>
        <FeatureGrid items={safety} />
      </section>

      <section class="section oss" aria-labelledby="oss-title">
        <div>
          <p class="kicker">Free to use</p>
          <h2 id="oss-title" class="section-title">Open source, built in the open</h2>
          <p class="section-lead">
            <strong class="name">udone</strong> is MIT licensed. Every design decision is written
            down as an ADR in GitHub Discussions, with what we measured and what is still undecided.
            Come and argue with them.
          </p>
        </div>
        <div class="oss-links">
          <ButtonLink variant="ghost" href={repo}>
            GitHub
          </ButtonLink>
          <ButtonLink variant="ghost" href={`${repo}/discussions`}>
            Discussions
          </ButtonLink>
          <ButtonLink variant="ghost" href={`${docs}/decisions`}>
            Design decisions
          </ButtonLink>
        </div>
      </section>

      <section class="cta" aria-labelledby="cta-title">
        <h2 id="cta-title">Start building with udone</h2>
        <p>Hot, simple, and nothing in the bowl you did not ask for.</p>
        <div class="hero-actions">
          <ButtonLink variant="primary" href={docs}>
            Get started
          </ButtonLink>
        </div>
      </section>
    </>
  );
}
