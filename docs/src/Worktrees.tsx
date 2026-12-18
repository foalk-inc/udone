import CodeBlock from "./components/CodeBlock.tsx";
import { BarChart, GroupedBarChart, range, StackedBarChart } from "./components/BarChart.tsx";
import { worktrees, type Single } from "./worktrees.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/worktree -udone ./udone -wasm udone-solid.wasm -n 15 -json report.json`;

const rawData = "https://github.com/udone-dev/udone/blob/main/docs/src/worktrees.data.ts";

const names: Record<string, string> = {
  udone: "udone",
  "vite+npm": "Vite, npm",
  "vite+pnpm": "Vite, pnpm",
  "vite+bun": "Vite, Bun",
  "vite+deno": "Vite, Deno",
};

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(1)} s`;
}

function megabytes(bytes: number): string {
  return bytes < 5e4 ? "0 MB" : `${(bytes / 1e6).toFixed(bytes < 1e7 ? 1 : 0)} MB`;
}

function find(cache: string, tool: string): Single {
  const found = worktrees.single.find((s) => s.cache === cache && s.tool === tool);
  if (!found) throw new Error(`benchmark has no ${tool} with a ${cache} cache`);
  return found;
}

export default function Worktrees() {
  const tools = worktrees.single.filter((s) => s.cache === "warm").map((s) => s.tool);

  return (
    <>
      <p>
        What a new git worktree costs before its page shows: <code>git worktree add</code>, the
        install, the dev server, and the first content in a browser. The app is the same React
        counter, committed with its lockfile, in udone and in Vite 8 under npm, pnpm, Bun and Deno.
        Each bar compares the median of {worktrees.single[0]?.runs} runs; <em>cold</em> means the
        tool's cache is empty, <em>warm</em> that another worktree has filled it.
      </p>

      <GroupedBarChart
        title="Time to the first page"
        cue="Shorter is better"
        series={[
          { label: "Warm cache", tone: "udone" },
          { label: "Cold cache", tone: "other" },
        ]}
        rows={tools.map((tool) => {
          const warm = find("warm", tool).median;
          const cold = find("cold", tool).median;
          return {
            label: names[tool] ?? tool,
            highlight: tool === "udone",
            values: [warm.totalMs, cold.totalMs],
            details: [seconds(warm.totalMs), seconds(cold.totalMs)],
            ranges: [range(warm.totalMsRange, seconds), range(cold.totalMsRange, seconds)],
          };
        })}
      />

      <StackedBarChart
        title="Where the time goes, with a warm cache"
        cue="Shorter is better"
        segments={[
          { label: "Checkout", colorVar: "--chart-seg-1" },
          { label: "Install", colorVar: "--chart-seg-2" },
          { label: "Dev server", colorVar: "--chart-seg-3" },
          { label: "First content", colorVar: "--chart-seg-4" },
        ]}
        rows={tools.map((tool) => {
          const m = find("warm", tool).median;
          return {
            label: names[tool] ?? tool,
            highlight: tool === "udone",
            values: [m.checkoutMs, m.installMs, m.serverMs, m.pageMs],
            detail: `checkout ${seconds(m.checkoutMs)}, install ${m.installMs === 0 ? "none" : seconds(m.installMs)}, dev server ${seconds(m.serverMs)}, first content ${seconds(m.pageMs)}`,
          };
        })}
      />

      <div class="chart-grid">
        <BarChart
          title="Disk added per worktree"
          cue="Smaller is better"
          items={worktrees.atOnce.map((m) => {
            const b = find("warm", m.tool).median.bytes;
            return {
              label: names[m.tool] ?? m.tool,
              value: b,
              highlight: m.tool === "udone",
              detail: `${megabytes(b)} (${find("warm", m.tool).median.files} files)`,
            };
          })}
        />
        <BarChart
          title={`${worktrees.atOnce[0]?.worktrees} worktrees at once`}
          cue="Shorter is better"
          items={worktrees.atOnce.map((m) => ({
            label: names[m.tool] ?? m.tool,
            value: m.totalMs,
            highlight: m.tool === "udone",
            detail: seconds(m.totalMs),
            range: range(m.totalMsRange, seconds),
          }))}
        />
      </div>

      <p>
        A file that is a hard link into a cache counts as no disk, and a file with two names counts
        once. The right chart makes {worktrees.atOnce[0]?.worktrees} worktrees together,{" "}
        {worktrees.atOnce[0]?.runs} times; git cannot add worktrees at the same time, so those adds
        go one by one for every tool.
      </p>

      <h3>What this is not</h3>
      <ul>
        <li>
          One machine, a shared GitHub Actions runner ({worktrees.machine}), and one OS. Hard
          links, junctions and file systems behave differently elsewhere, and a laptop's disk is
          not a runner's.
        </li>
        <li>
          The real npm registry and jsDelivr, so a cold cache depends on the network of the day.
          Totals vary from run to run, so read the bars as approximate.
        </li>
        <li>
          React with no Tailwind. A cold udone cache stays empty: dev answers from{" "}
          <code>js.lock</code> and the browser loads the packages from the CDN, so udone's page
          step includes the downloads that an install does for the others.
        </li>
        <li>
          All Vite rows run the same <code>node</code> and <code>vite</code>; only the install
          differs. Production builds are not compared here.
        </li>
        <li>First content is the first element in the page's root, with no network emulation.</li>
      </ul>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/worktree</code> in the repository; the{" "}
        <a href={rawData}>raw numbers on GitHub</a> are its <code>-json</code> output from{" "}
        {worktrees.date}, taken at revision <code>{worktrees.commit}</code> with{" "}
        {worktrees.versions.join(", ")}.
      </p>
    </>
  );
}
