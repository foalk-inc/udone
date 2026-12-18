import { For, Show } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import Build from "./Build.tsx";
import Hmr from "./Hmr.tsx";
import Large from "./Large.tsx";
import Worktrees from "./Worktrees.tsx";
import PageLoad from "./PageLoad.tsx";
import Footprint from "./Footprint.tsx";
import Playground from "./Playground.tsx";
import { build, buildLarge } from "./build.data.ts";
import { footprint } from "./footprint.data.ts";
import { hmr } from "./hmr.data.ts";
import { large } from "./large.data.ts";
import { playground } from "./playground.data.ts";
import { worktrees } from "./worktrees.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/hmr -udone ./udone -wasm udone-solid.wasm -json hmr.json`;

const workflow = "https://github.com/udone-dev/udone/blob/main/.github/workflows/bench.yml";

const bench = "https://github.com/udone-dev/udone/tree/main/bench";

/** The workflow runs the numbers on this page come from. */
const runs = [
  ...new Set(
    [build, buildLarge, hmr, large, worktrees, footprint, playground].flatMap((r) =>
      (r.replicas ?? []).map((x) => x.run)
    ),
  ),
];

const replicas = worktrees.replicas?.length ?? 0;

export default function Benchmarks() {
  return (
    <>
      <p>
        udone against Vite on the same apps, and udone's playground against Sandpack and
        WebContainer. How they are measured is at the end.
      </p>

      <h2>Production build</h2>
      <Build />

      <h2>Showing an edit</h2>
      <Hmr />

      <h2>Starting the dev server</h2>
      <Large />

      <h2>A new git worktree</h2>
      <Worktrees />

      <h2>Loading the built page</h2>
      <PageLoad />

      <h2>Install size</h2>
      <Footprint />

      <h2>Browser playground</h2>
      <Playground />

      <h2>How these are measured</h2>
      <p>
        Every number comes from the <a href={workflow}>Bench workflow</a> on GitHub Actions (
        {worktrees.machine}).{" "}
        <Show when={replicas > 1} fallback="Each figure is the median of its runs. ">
          Runners differ in speed, so each benchmark runs on {replicas} at once; a figure is the
          median of their medians, and the thin mark on a bar spans the lowest to the highest.{" "}
        </Show>
        The apps are a React counter and a generated React app of {buildLarge.modules} components;
        pages load in headless {playground.browser}.
        <Show when={runs.length > 0}>
          {" "}The JSON behind every chart is in the artifacts of{" "}
          <For each={runs}>
            {(run, i) => (
              <>
                <Show when={i() > 0}>, </Show>
                <a href={`https://github.com/udone-dev/udone/actions/runs/${run}`}>run {run}</a>
              </>
            )}
          </For>
          .
        </Show>
      </p>

      <h2>Run it yourself</h2>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        Each benchmark is a program in <a href={bench}>bench/</a>; the workflow shows the flags
        each runs with.
      </p>
    </>
  );
}
