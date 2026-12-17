import { Show } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import { GroupedBarChart, range } from "./components/BarChart.tsx";
import Playground from "./Playground.tsx";
import Worktrees from "./Worktrees.tsx";
import Footprint from "./Footprint.tsx";
import Build, { comparison } from "./Build.tsx";
import Hmr from "./Hmr.tsx";
import Large from "./Large.tsx";
import { worktrees } from "./worktrees.data.ts";
import { results, type Metric, type Report } from "./benchmarks.data.ts";
import { latest, released } from "./release.ts";

// From 0.4.0 build writes the packages into its output and has no -cdn.
const reproduce = () =>
  `udone build ${released("0.4.0", latest()) ? "" : "-cdn https://127.0.0.1:8443/npm/ "}-out dist site
go run ./bench/pageload -dist dist -tree <cache>/trees/<lock id> -json report.json`;

const rawData = "https://github.com/udone-dev/udone/blob/main/docs/src/benchmarks.data.ts";

const workflow = "https://github.com/udone-dev/udone/blob/main/.github/workflows/bench.yml";

function metric(report: Report, name: string): Metric {
  const found = report.metrics.find((m) => m.name === name);
  if (!found) throw new Error(`benchmark ${report.protocol} ${report.rttMs} ms has no ${name}`);
  return found;
}

function network(report: Report): string {
  if (report.rttMs === 0 && report.mbps === 0) return "No emulation";
  const bandwidth = report.mbps === 0 ? "unlimited" : `${report.mbps} Mbit/s`;
  const net = `${report.protocol === "h2" ? "HTTP/2" : "HTTP/1.1"}, ${report.rttMs} ms, ${bandwidth}`;
  return report.repeat ? `${net}, returning` : net;
}

export default function Benchmarks() {
  return (
    <>
      <Show
        when={worktrees.replicas}
        fallback={
          <p>
            Measured by the <a href={workflow}>Bench workflow</a> on a GitHub Actions runner (
            {worktrees.machine}). Charts below show relative comparisons; each section links to its
            raw JSON numbers in GitHub. A shared runner is not a quiet machine, so read the bars as
            reference comparisons.
          </p>
        }
      >
        {(replicas) => (
          <p>
            Measured by the <a href={workflow}>Bench workflow</a>, which runs every benchmark{" "}
            {replicas().length} times at once, each on its own GitHub Actions runner (
            {worktrees.machine}): runners differ in speed by up to a third from one to the next.
            Each figure is the median of the {replicas().length} runs' medians, and each
            comparison the median of their changes; the thin mark on a bar spans the lowest to the
            highest of the {replicas().length}, and a bar's tooltip gives that range. Each section
            links to its raw JSON numbers in GitHub.
          </p>
        )}
      </Show>

      <h2>Browser playground, against Sandpack and WebContainer</h2>
      <Playground />

      <h2>A new git worktree</h2>
      <Worktrees />

      <h2>What installing brings, against Vite</h2>
      <Footprint />

      <h2>A production build, against Vite</h2>
      <Build />

      <h2>Edits in the dev server, against Vite</h2>
      <Hmr />

      <h2>Large apps, against Vite</h2>
      <Large />

      <h2>What modulepreload does</h2>
      <p>
        Time until the page shows its first content, and until its largest paint, for the same
        build of this site with and without the <code>modulepreload</code> links that{" "}
        <code>build</code> writes. Each pair compares the median of {results[0]?.runs} loads in
        fresh browser contexts with caches off. The returning visit loads the page again after a
        first load, with the cache on: files whose names carry their hash, the packages among them,
        are kept; the rest, such as the page, is checked with the server.
      </p>

      <div class="chart-grid">
        <GroupedBarChart
          title="First content"
          cue="Shorter is better"
          series={[
            { label: "With modulepreload", tone: "udone" },
            { label: "Without", tone: "other" },
          ]}
          rows={results.map((r) => {
            const m = metric(r, "ready");
            const ms = (n: number) => `${n.toFixed(0)} ${m.unit}`;
            return {
              label: network(r),
              values: [m.preload.median, m.plain.median],
              details: [ms(m.preload.median), ms(m.plain.median)],
              ranges: [range(m.preload.medianRange, ms), range(m.plain.medianRange, ms)],
              note: comparison(m, "without", "with modulepreload"),
            };
          })}
        />
        <GroupedBarChart
          title="Largest paint"
          cue="Shorter is better"
          series={[
            { label: "With modulepreload", tone: "udone" },
            { label: "Without", tone: "other" },
          ]}
          rows={results.map((r) => {
            const m = metric(r, "lcp");
            const ms = (n: number) => `${n.toFixed(0)} ${m.unit}`;
            return {
              label: network(r),
              values: [m.preload.median, m.plain.median],
              details: [ms(m.preload.median), ms(m.plain.median)],
              ranges: [range(m.preload.medianRange, ms), range(m.plain.medianRange, ms)],
              note: comparison(m, "without", "with modulepreload"),
            };
          })}
        />
      </div>

      <Show when={results.some((r) => Object.values(r.stalled).some((n) => n > 0))}>
        <p>
          A few emulated-network loads hung for over 10 s and are left out of the medians; they
          occur only under browser network throttling with many concurrent requests.
        </p>
      </Show>

      <h3>What this is not</h3>
      <ul>
        <li>
          A lab, not your users: headless {results[0]?.browser} on a Linux runner, packages
          served from the same machine, network speed and delay emulated by the browser.
        </li>
        <li>The cache is empty on every load but the returning visit's.</li>
        <li>One app, this site. Another with a deeper or shallower import graph moves the numbers.</li>
      </ul>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce()} label="Reproduce" />
      <p>
        The tool is <code>bench/pageload</code> in the repository; the{" "}
        <a href={rawData}>raw numbers on GitHub</a> are its <code>-json</code> output, taken at
        revision <code>{results[0]?.commit}</code>.
      </p>
    </>
  );
}
