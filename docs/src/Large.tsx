import { BuildCache, buildLabel, LoadChart } from "./Build.tsx";
import CodeBlock from "./components/CodeBlock.tsx";
import { BarChart, GroupedBarChart, range } from "./components/BarChart.tsx";
import { buildLarge } from "./build.data.ts";
import { large } from "./large.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/large -udone ./udone -wasm udone-solid.wasm -json dev.json
go run ./bench/build -udone ./udone -wasm udone-solid.wasm -modules 1000 -json build.json`;

const rawData = "https://github.com/udone-dev/udone/blob/main/docs/src/large.data.ts";

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(2)} s`;
}

export default function Large() {
  const modules = Array.from(new Set(large.results.map((r) => r.modules)));
  const findStart = (tool: string, modCount: number, start: string) =>
    large.results.find((r) => r.tool === tool && r.modules === modCount && r.start === start);

  return (
    <>
      <p>
        Generated React apps: a tree of components, each with its own state, four children each,
        the same source for both tools. Real apps differ in shape; these show how each tool scales
        with the number of modules.
      </p>

      <h3>Dev server: start to the first page</h3>
      <p>
        A new server each time, then the page in a fresh browser context, until the whole tree has
        rendered. Vite pre-bundles packages into <code>node_modules/.vite</code>: <em>first</em>{" "}
        starts without it, as a new clone has none, <em>again</em> with it. udone keeps nothing per
        app.
      </p>
      <GroupedBarChart
        title="Dev server start to first page"
        cue="Shorter is better"
        series={[
          { label: "First start", tone: "other" },
          { label: "With cache (again)", tone: "udone" },
        ]}
        rows={modules.flatMap((modCount) => {
          const udoneFirst = findStart("udone", modCount, "first");
          const udoneAgain = findStart("udone", modCount, "again");
          const viteFirst = findStart("vite", modCount, "first");
          const viteAgain = findStart("vite", modCount, "again");
          return [
            {
              label: `udone (${modCount})`,
              highlight: true,
              values: [udoneFirst?.totalMs.median ?? 0, udoneAgain?.totalMs.median ?? 0],
              details: [
                seconds(udoneFirst?.totalMs.median ?? 0),
                seconds(udoneAgain?.totalMs.median ?? 0),
              ],
              ranges: [
                range(udoneFirst?.totalMs.medianRange, seconds),
                range(udoneAgain?.totalMs.medianRange, seconds),
              ],
            },
            {
              label: `Vite (${modCount})`,
              values: [viteFirst?.totalMs.median ?? 0, viteAgain?.totalMs.median ?? 0],
              details: [
                seconds(viteFirst?.totalMs.median ?? 0),
                seconds(viteAgain?.totalMs.median ?? 0),
              ],
              ranges: [
                range(viteFirst?.totalMs.medianRange, seconds),
                range(viteAgain?.totalMs.medianRange, seconds),
              ],
            },
          ];
        })}
      />
      <p>Medians of {large.results[0]?.runs} starts each.</p>

      <h3>Production build of {buildLarge.modules} components</h3>
      <div class="chart-grid">
        <BarChart
          title="Build time"
          cue="Shorter is better"
          items={buildLarge.builds.map((b) => ({
            label: buildLabel(b.tool),
            value: b.medianMs,
            highlight: b.tool !== "vite",
            detail: seconds(b.medianMs),
            range: range(b.medianMsRange, seconds),
          }))}
        />
        <BarChart
          title="Files written"
          cue="Fewer is better"
          items={buildLarge.builds.map((b) => ({
            label: buildLabel(b.tool),
            value: b.files,
            highlight: b.tool !== "vite",
            detail: `${b.files} files`,
          }))}
        />
      </div>
      <BuildCache />
      <p>
        At this size udone builds in about three-fifths of Vite's time with its cache cleared, and in a little over
        half rebuilding with it. Its output loads in as many requests as the counter's and
        transfers about a seventeenth more than Vite's. Over HTTP/1.1 it is ready about a fiftieth
        later; over HTTP/2, with no emulation and on a returning visit, the two are
        within the noise. The load is
        tracked in{" "}
        <a href="https://github.com/udone-dev/udone/issues/83">#83</a>.
      </p>
      <LoadChart report={buildLarge} />

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tools are <code>bench/large</code> and <code>bench/build</code>; the{" "}
        <a href={rawData}>raw numbers on GitHub</a> are their <code>-json</code> output at revision{" "}
        <code>{large.commit}</code>.
      </p>
    </>
  );
}
