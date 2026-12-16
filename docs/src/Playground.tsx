import CodeBlock from "./components/CodeBlock.tsx";
import { BarChart, ChartBadges } from "./components/BarChart.tsx";
import { playground, type PlaygroundEngine } from "./playground.data.ts";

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

function bars(
  value: (e: PlaygroundEngine) => number,
  detail: (e: PlaygroundEngine) => string,
) {
  return playground.engines.map((e) => ({
    label: engineNames[e.name] ?? e.name,
    value: value(e),
    highlight: isUdone(e.name),
    detail: detail(e),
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

      <div class="chart-grid">
        <BarChart
          title="Cold load"
          cue="Shorter is better"
          items={bars((e) => e.cold_ms.median, (e) => formatMs(e.cold_ms.median))}
        />
        <BarChart
          title="Warm reload"
          cue="Shorter is better"
          items={bars((e) => e.warm_ms.median, (e) => formatMs(e.warm_ms.median))}
        />
        <BarChart
          title="Live edit"
          cue="Shorter is better"
          items={bars((e) => e.edit_ms.median, (e) => `${e.edit_ms.median.toFixed(1)} ms`)}
        />
        <BarChart
          title="Network requests"
          cue="Fewer is better"
          items={bars((e) => e.requests.median, (e) => `${e.requests.median.toFixed(0)} requests`)}
        />
        <BarChart
          title="Transferred size"
          cue="Smaller is better"
          items={bars((e) => e.transfer_mb.median, (e) => `${e.transfer_mb.median.toFixed(1)} MB`)}
        />
        <BarChart
          title="JS heap"
          cue="Smaller is better"
          items={bars((e) => e.js_heap_mb.median, (e) => `${e.js_heap_mb.median.toFixed(1)} MB`)}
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
