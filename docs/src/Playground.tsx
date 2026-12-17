import CodeBlock from "./components/CodeBlock.tsx";
import { BarChart, ChartBadges, range } from "./components/BarChart.tsx";
import { playground, type PlaygroundEngine, type PlaygroundStat } from "./playground.data.ts";

const reproduce = `GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o play/src/wasm/udone.wasm ./cmd/udone-wasm
go run ./bench/playground -n 5 -edits 5 -json report.json`;

const rawData = "https://github.com/udone-dev/udone/blob/main/docs/src/playground.data.ts";

const engineNames: Record<string, string> = {
  udone: "udone (React)",
  "udone-solid": "udone (Solid)",
  sandpack: "Sandpack",
  webcontainer: "WebContainer",
};

function isUdone(name: string): boolean {
  return name === "udone" || name === "udone-solid";
}

function formatMs(ms: number): string {
  return ms >= 1000 ? `${(ms / 1000).toFixed(2)} s` : `${ms.toFixed(0)} ms`;
}

function bars(stat: (e: PlaygroundEngine) => PlaygroundStat, format: (n: number) => string) {
  return playground.engines.map((e) => ({
    label: engineNames[e.name] ?? e.name,
    value: stat(e).median,
    highlight: isUdone(e.name),
    detail: format(stat(e).median),
    range: range(stat(e).medianRange, format),
  }));
}

export default function Playground() {
  return (
    <>
      <p>
        The same Counter app running entirely in headless Chrome across browser-native playground
        engines: <a href="https://play.udone.dev/">udone</a> (React and Solid), CodeSandbox{" "}
        <code>Sandpack</code>, and StackBlitz <code>WebContainer</code>. Each bar shows the median
        of {playground.runs} cold/warm runs and {playground.runs * playground.edits} live edits.
      </p>
      <p data-since="0.6.0">
        An edit updates udone's preview in place, as <code>udone dev</code> updates its page: the
        page keeps running, so React and the other packages are not loaded again, a component takes
        its new code through React Fast Refresh or Solid's hot reload, and a style sheet its new
        text. React's components keep their state, as in <code>udone dev</code>. Where{" "}
        <code>udone dev</code> would reload the page, the preview loads anew: an edit of{" "}
        <code>index.html</code>, <code>package.json</code> or a JSON file, of a module that does
        not accept updates (one with no components, or any of Preact's), a package imported anew, a
        file added or removed, and the first edit after the preview threw.
      </p>

      <div class="chart-grid">
        <BarChart
          title="Cold load"
          cue="Shorter is better"
          items={bars((e) => e.cold_ms, formatMs)}
        />
        <BarChart
          title="Warm reload"
          cue="Shorter is better"
          items={bars((e) => e.warm_ms, formatMs)}
        />
        <BarChart
          title="Live edit"
          cue="Shorter is better"
          items={bars((e) => e.edit_ms, (n) => `${n.toFixed(1)} ms`)}
        />
        <BarChart
          title="Network requests"
          cue="Fewer is better"
          items={bars((e) => e.requests, (n) => `${n.toFixed(0)} requests`)}
        />
        <BarChart
          title="Transferred size"
          cue="Smaller is better"
          items={bars((e) => e.transfer_mb, (n) => `${n.toFixed(1)} MB`)}
        />
        <BarChart
          title="JS heap"
          cue="Smaller is better"
          items={bars((e) => e.js_heap_mb, (n) => `${n.toFixed(1)} MB`)}
        />
      </div>

      <ChartBadges
        title="Browser isolation headers"
        items={playground.engines.map((e) => ({
          label: `${engineNames[e.name] ?? e.name} · COOP/COEP`,
          value: e.coop_coep_required ? "Required" : "None required",
          highlight: isUdone(e.name),
        }))}
      />

      <h3>What this is not</h3>
      <ul>
        <li>
          One Counter app, measured on a shared GitHub Actions runner ({playground.machine}) with{" "}
          {playground.browser}. Real multi-file projects and user networks will differ.
        </li>
        <li>
          <code>udone</code> serves its local WebAssembly assets from localhost while loading npm
          packages from the real CDN; <code>Sandpack</code> and <code>WebContainer</code> fetch
          their runtime and packages from their public CDNs.
        </li>
        <li>
          <code>WebContainer</code> boots a full Node.js + Vite environment in the browser, so it
          supports arbitrary Node tooling at the cost of startup time, transfer size, and{" "}
          <code>COOP</code>/<code>COEP</code> isolation headers.
        </li>
      </ul>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/playground</code>; the <a href={rawData}>raw numbers on GitHub</a>{" "}
        come from <a href={playground.runUrl}>Bench workflow run</a> on {playground.date} at
        revision <code>{playground.commit}</code>.
      </p>
    </>
  );
}
